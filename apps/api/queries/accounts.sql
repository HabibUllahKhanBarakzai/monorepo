-- Query names are business language. The rule "a deleted account keeps its
-- phone number" lives in exactly one place — the unique constraint on
-- `users.phone` — and the lookups below deliberately do not filter deleted rows
-- out of the phone path, so a deleted account cannot be signed up again.

-- name: FetchUserByPhone :one
select *
from users
where phone = $1;

-- name: FetchUserByID :one
select *
from users
where id = $1;

-- name: UserIsAdmin :one
select exists(
    select 1 from users
    where id = $1 and staff_role = 'admin' and deleted_at is null
) as is_admin;

-- name: PromoteUserToAdmin :one
update users
set staff_role = 'admin', updated_at = now()
where phone = $1 and deleted_at is null
returning *;

-- name: InsertUser :one
insert into users (phone, locale)
values ($1, $2)
returning *;

-- name: OpenUserWallet :one
insert into ledger_accounts (kind, owner_user_id)
values ('user_wallet', $1)
returning *;

-- name: ClaimHandle :one
-- Stage 1.3. The unique index is what actually resolves a race between two
-- accounts claiming the same handle; this returns the winner's row.
update users
set handle     = $2,
    locale     = $3,
    updated_at = now()
where id = $1
  and deleted_at is null
returning *;

-- name: HandleIsClaimed :one
select exists (select 1 from users where handle = $1) as claimed;

-- name: HandleIsReserved :one
select exists (select 1 from reserved_handles where handle = $1) as reserved;

-- name: FetchAccount :one
-- The read model behind `SelfUser`: one row carrying identity, the seller
-- capability and every verification axis. Handlers never assemble this.
select sqlc.embed(u),
       s.kind                             as seller_kind,
       s.city                             as seller_city,
       s.trust_tier                       as seller_trust_tier,
       s.cod_enabled                      as seller_cod_enabled,
       s.cod_ceiling_paisa                as seller_cod_ceiling_paisa,
       s.storefront_name                  as seller_storefront_name,
       s.storefront_slug                  as seller_storefront_slug,
       s.storefront_bio                   as seller_storefront_bio,
       s.logo_url                         as seller_logo_url,
       s.banner_url                       as seller_banner_url,
       s.fbr_status                       as seller_fbr_status,
       s.created_at                       as seller_created_at,
       coalesce(c.state, 'not_submitted') as cnic_state,
       c.rejection_reason                 as cnic_rejection_reason,
       c.cnic_last4                       as cnic_last4,
       (d.seller_user_id is not null)::boolean as payout_destination_set,
       (select count(*)::bigint
          from orders o
         where o.buyer_user_id = u.id
           and o.status = 'completed'
           and o.payment_method in ('card', 'wallet')) as completed_prepaid_orders
from users u
         left join sellers s on s.user_id = u.id
         left join cnic_verifications c on c.user_id = u.id
         left join payout_destinations d on d.seller_user_id = u.id
where u.id = $1
  and u.deleted_at is null;

-- name: InsertSeller :one
-- Solo and boutique differ only in the storefront columns. Buyer eligibility
-- remains gated by prepaid history; seller COD policy has a conservative default.
insert into sellers (user_id, kind, city,
                     replica_policy_accepted_at,
                     condition_disclosure_accepted_at,
                     on_platform_dealing_accepted_at,
                     storefront_name, storefront_slug, storefront_bio,
                     logo_url, banner_url, fbr_status)
values ($1, $2, $3, $4, $4, $4, $5, $6, $7, $8, $9, $10)
returning *;

-- name: StorefrontSlugIsClaimed :one
select exists (select 1 from sellers where storefront_slug = $1) as claimed;

-- name: InsertOtpChallenge :one
insert into otp_challenges (phone, code_hash, expires_at, resend_available_at, attempts_remaining)
values ($1, $2, $3, $4, $5)
returning *;

-- name: FetchLatestOtpChallengeForPhone :one
select *
from otp_challenges
where phone = $1
order by created_at desc
limit 1;

-- name: FetchOtpChallenge :one
select *
from otp_challenges
where id = $1;

-- name: LockPhoneForOtp :exec
-- Serialises code issuance for one number.
--
-- The cooldown check and the insert that follows it are a read-then-write, and
-- without this a burst of concurrent requests all read "no live challenge" and
-- all send an SMS. Transaction-scoped, so it is released by commit or rollback
-- with nothing to remember to unlock. Keyed on the number, so two people
-- signing up at once never wait on each other.
select pg_advisory_xact_lock(hashtext(@phone::text));

-- name: RetireLiveOtpChallengesForPhone :exec
-- Issuing a new code invalidates the previous one. Without this, every resend
-- widens the window in which an older code is still accepted.
update otp_challenges
set consumed_at = now()
where phone = $1
  and consumed_at is null;

-- name: SpendOtpAttempt :one
-- One statement so two concurrent guesses cannot both read "1 attempt left".
update otp_challenges
set attempts_remaining = attempts_remaining - 1
where id = $1
  and attempts_remaining > 0
  and consumed_at is null
returning *;

-- name: ConsumeOtpChallenge :one
-- The `consumed_at is null` predicate is the replay defence: a second verify of
-- the same correct code updates no rows.
update otp_challenges
set consumed_at = now()
where id = $1
  and consumed_at is null
returning *;

-- name: InsertSession :one
insert into sessions (user_id, token_hash, expires_at, user_agent)
values ($1, $2, $3, $4)
returning id, user_id, created_at, expires_at, revoked_at;

-- name: FetchLiveSessionUser :one
-- Expired, revoked, and belonging-to-a-deleted-account are all "no session",
-- resolved in the query rather than in three Go branches that can disagree.
--
-- The instant is a parameter rather than now(): escrow, dispute windows and
-- session lifetime are all clock-driven rules, and a journey test cannot wait
-- thirty days for one to lapse.
select s.id as session_id, u.id as user_id
from sessions s
         join users u on u.id = s.user_id
where s.token_hash = $1
  and s.revoked_at is null
  and s.expires_at > @as_of::timestamptz
  and u.deleted_at is null;

-- name: RevokeSession :exec
update sessions
set revoked_at = now()
where token_hash = $1
  and revoked_at is null;

-- name: CountRateLimitHit :one
-- Fixed window. Returns the count including this hit, so the caller compares
-- against the limit without a second round trip.
insert into rate_limit_counters (bucket, window_start, hits)
values ($1, $2, 1)
on conflict (bucket, window_start)
    do update set hits = rate_limit_counters.hits + 1
returning hits;

-- name: DeleteExpiredRateLimitWindows :exec
delete
from rate_limit_counters
where window_start < $1;
