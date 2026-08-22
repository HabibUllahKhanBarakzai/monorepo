-- Payout destinations ------------------------------------------------------------

-- name: UpsertPayoutDestination :one
-- One destination per seller. Replacing it rewrites the row; requested payouts
-- keep their own snapshot, so an edit here cannot redirect a transfer that
-- operations has already been told to make.
insert into payout_destinations (
    seller_user_id, kind, account_holder_name, account_identifier, bank_name, masked_identifier
) values (
    @seller_user_id, @kind, @account_holder_name, @account_identifier, @bank_name, @masked_identifier
)
on conflict (seller_user_id) do update set
    kind                = excluded.kind,
    account_holder_name = excluded.account_holder_name,
    account_identifier  = excluded.account_identifier,
    bank_name           = excluded.bank_name,
    masked_identifier   = excluded.masked_identifier,
    updated_at          = now()
returning *;

-- name: FetchPayoutDestination :one
select * from payout_destinations where seller_user_id = @seller_user_id;

-- name: FetchPayoutReadiness :one
-- Every axis a seller can see about their own payout readiness, in one row.
-- Selected from sellers so a non-seller is a no-row result rather than a row of
-- nulls that reads like a seller with nothing set up.
select d.kind                as destination_kind,
       d.account_holder_name as destination_account_holder,
       d.bank_name           as destination_bank_name,
       d.masked_identifier   as destination_masked_identifier,
       d.updated_at          as destination_updated_at,
       (select count(*)::bigint
          from orders o
         where o.buyer_user_id = s.user_id
           and o.status = 'completed'
           and o.payment_method in ('card', 'wallet')) as completed_prepaid_orders
from sellers s
         left join payout_destinations d on d.seller_user_id = s.user_id
where s.user_id = @seller_user_id;
