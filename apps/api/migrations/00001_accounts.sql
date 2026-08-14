-- Accounts, the seller capability, and the plumbing signup needs.
--
-- Selling is a capability, not a user type: there is no role column on `users`,
-- and a `sellers` row existing is what enables listing. Solo and boutique share
-- one table because escrow, payouts, COD gating and disputes are identical
-- between them.

-- +goose Up
-- +goose StatementBegin
create extension if not exists pgcrypto;
-- +goose StatementEnd

-- +goose StatementBegin
create table users (
    id          uuid primary key default gen_random_uuid(),

    -- E.164, normalised before it ever reaches this table. Unique without a
    -- `deleted_at is null` predicate on purpose: a deleted account keeps its
    -- number locked. Pakistani SIMs are recycled, and inheriting a stranger's
    -- purchase history is worse than an occasional support ticket.
    phone       text        not null unique
                            constraint users_phone_is_e164
                            check (phone ~ '^\+923[0-9]{9}$'),

    -- Null until Stage 1.3. Stored already-lowercased, so a plain unique index
    -- is enough to make `Sana` and `sana` collide.
    handle      text        unique
                            constraint users_handle_shape
                            check (handle ~ '^[a-z0-9_.]{3,30}$'),

    locale      text        not null default 'en'
                            constraint users_locale_supported
                            check (locale in ('en', 'ur')),

    -- Collected at CNIC verification, never at signup, and never rendered to a
    -- counterparty. `PublicUser` has no field that could carry it.
    legal_name  text,

    -- Never set through a public endpoint. Admins are seeded or promoted by CLI.
    staff_role  text        constraint users_staff_role_known
                            check (staff_role is null or staff_role in ('admin')),

    created_at  timestamptz not null default now(),
    updated_at  timestamptz not null default now(),

    -- Deletion is soft only. A user with ledger entries cannot be hard-deleted;
    -- the ledger is append-only by design.
    deleted_at  timestamptz
);
-- +goose StatementEnd

-- +goose StatementBegin
create table reserved_handles (
    handle text primary key
);
-- +goose StatementEnd

-- +goose StatementBegin
insert into reserved_handles (handle) values
    ('admin'), ('administrator'), ('preloved'), ('preloved_pk'), ('prelovedpk'),
    ('support'), ('help'), ('official'), ('staff'), ('team'), ('moderator'),
    ('security'), ('billing'), ('payments'), ('payouts'), ('escrow'),
    ('api'), ('www'), ('app'), ('mail'), ('root'), ('system'), ('null'),
    ('shop'), ('store'), ('boutique'), ('seller'), ('buyer'), ('me'), ('new');
-- +goose StatementEnd

-- Wallets. A balance is the sum of an account's entries and is never stored, so
-- this table holds identity only. Entries arrive with the money slice.
-- +goose StatementBegin
create table ledger_accounts (
    id            uuid primary key default gen_random_uuid(),
    kind          text        not null
                              constraint ledger_accounts_kind_known
                              check (kind in ('user_wallet', 'platform_escrow', 'platform_revenue')),
    owner_user_id uuid        references users (id),
    currency      text        not null default 'PKR'
                              constraint ledger_accounts_currency_supported
                              check (currency = 'PKR'),
    created_at    timestamptz not null default now(),

    -- One wallet per user. The signup transaction creates the `users` row and
    -- this row together; separating them produces users without wallets and
    -- payouts that fail at the worst possible moment.
    constraint ledger_accounts_one_wallet_per_user
        unique (kind, owner_user_id),
    constraint ledger_accounts_user_wallet_has_owner
        check ((kind = 'user_wallet') = (owner_user_id is not null))
);
-- +goose StatementEnd

-- +goose StatementBegin
create table sellers (
    -- One user per seller account at MVP. Supporting boutique staff later means
    -- a join table and a backfill — real work, not free.
    user_id           uuid primary key references users (id),

    kind              text        not null
                                  constraint sellers_kind_known
                                  check (kind in ('solo', 'boutique')),

    -- Drives courier serviceability and rate quoting. Not restricted to the
    -- acquisition cities; national shipping exists from launch.
    city              text        not null,

    -- Denormalised rather than derived: checkout needs it synchronously to
    -- compute a COD ceiling. A worker recomputes it.
    trust_tier        text        not null default 'new'
                                  constraint sellers_trust_tier_known
                                  check (trust_tier in ('new', 'established', 'trusted')),

    -- COD unlocks after one delivered prepaid order, never at signup.
    cod_enabled       boolean     not null default false,
    cod_ceiling_paisa bigint      not null default 0
                                  constraint sellers_cod_ceiling_non_negative
                                  check (cod_ceiling_paisa >= 0),
    constraint sellers_cod_ceiling_requires_cod
        check (cod_enabled or cod_ceiling_paisa = 0),

    -- Three separate acceptances, not one checkbox: each carries a different
    -- consequence, and a single boolean cannot evidence which was read. Stored
    -- as timestamps because "when did they accept" is the question a dispute
    -- actually asks.
    replica_policy_accepted_at      timestamptz not null,
    condition_disclosure_accepted_at timestamptz not null,
    on_platform_dealing_accepted_at  timestamptz not null,

    -- Boutique only. The slug is an SEO surface, so it should not churn.
    storefront_name   text,
    storefront_slug   text        unique
                                  constraint sellers_storefront_slug_shape
                                  check (storefront_slug ~ '^[a-z0-9-]{3,40}$'),
    storefront_bio    text        constraint sellers_storefront_bio_length
                                  check (char_length(storefront_bio) <= 280),
    logo_url          text,
    banner_url        text,

    -- Captured now, acted on once a tax advisor has confirmed the rate
    -- consequences of filer status under the Finance Act 2026.
    fbr_status        text        constraint sellers_fbr_status_known
                                  check (fbr_status is null or fbr_status in ('filer', 'non_filer', 'unsure')),

    created_at        timestamptz not null default now(),
    updated_at        timestamptz not null default now(),

    -- The discriminator earns its keep here: a boutique without a storefront is
    -- unreachable, and a solo seller with one is a presentation bug that would
    -- otherwise reach production.
    constraint sellers_boutique_has_storefront
        check ((kind = 'boutique') = (storefront_name is not null and storefront_slug is not null))
);
-- +goose StatementEnd

-- +goose StatementBegin
create index sellers_city_idx on sellers (city);
-- +goose StatementEnd

-- OTP challenges. Rows are kept after use so a replayed code is a recognised
-- failure rather than an unknown challenge.
-- +goose StatementBegin
create table otp_challenges (
    id                  uuid primary key default gen_random_uuid(),
    phone               text        not null,

    -- HMAC-SHA256 under a server-held pepper. A six-digit code has 10^6
    -- preimages, so a bare digest is trivially reversible offline; the pepper is
    -- what makes a leaked table useless without also leaking the process env.
    code_hash           bytea       not null,

    expires_at          timestamptz not null,
    resend_available_at timestamptz not null,
    attempts_remaining  smallint    not null default 3
                                    constraint otp_challenges_attempts_non_negative
                                    check (attempts_remaining >= 0),
    consumed_at         timestamptz,
    created_at          timestamptz not null default now()
);
-- +goose StatementEnd

-- Finds the live challenge for a number, and drives the resend cooldown.
-- +goose StatementBegin
create index otp_challenges_phone_created_idx on otp_challenges (phone, created_at desc);
-- +goose StatementEnd

-- +goose StatementBegin
create table sessions (
    id         uuid primary key default gen_random_uuid(),
    user_id    uuid        not null references users (id),

    -- The raw token is returned once and never stored. A leaked table cannot be
    -- replayed against the API.
    token_hash bytea       not null unique,

    created_at timestamptz not null default now(),
    expires_at timestamptz not null,
    revoked_at timestamptz,
    user_agent text,
    ip         inet
);
-- +goose StatementEnd

-- +goose StatementBegin
create index sessions_user_idx on sessions (user_id) where revoked_at is null;
-- +goose StatementEnd

-- CNIC review state. The images themselves are never stored here and never
-- outlive the decision — what survives is the decision, the reviewer, the
-- timestamp, the structured reason, and the last four digits.
-- +goose StatementBegin
create table cnic_verifications (
    user_id          uuid primary key references users (id),
    state            text        not null default 'not_submitted'
                                 constraint cnic_verifications_state_known
                                 check (state in ('not_submitted', 'submitted', 'under_review', 'verified', 'rejected')),

    -- Structured, never free text: the seller sees the reason and can resubmit.
    rejection_reason text        constraint cnic_verifications_reason_known
                                 check (rejection_reason is null or rejection_reason in (
                                     'illegible', 'expired_card', 'name_mismatch', 'selfie_mismatch',
                                     'card_not_held', 'suspected_forgery', 'duplicate_cnic')),
    cnic_last4       text        constraint cnic_verifications_last4_shape
                                 check (cnic_last4 is null or cnic_last4 ~ '^[0-9]{4}$'),

    submitted_at     timestamptz,
    decided_at       timestamptz,
    decided_by       uuid        references users (id),

    constraint cnic_verifications_rejected_has_reason
        check ((state = 'rejected') = (rejection_reason is not null))
);
-- +goose StatementEnd

-- Fixed-window counters for OTP request limits, per phone and per IP. Postgres
-- rather than Redis so the limit survives a restart and so there is one store of
-- record for abuse signals.
-- +goose StatementBegin
create table rate_limit_counters (
    bucket       text        not null,
    window_start timestamptz not null,
    hits         integer     not null default 0,
    primary key (bucket, window_start)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table if exists rate_limit_counters;
drop table if exists cnic_verifications;
drop table if exists sessions;
drop table if exists otp_challenges;
drop table if exists sellers;
drop table if exists ledger_accounts;
drop table if exists reserved_handles;
drop table if exists users;
-- +goose StatementEnd
