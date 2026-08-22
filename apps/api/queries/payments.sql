-- name: LockSellerPayments :one
select s.user_id from sellers s where s.user_id = sqlc.arg(seller_user_id) for update;

-- name: FetchSellerPaymentIdentity :one
select s.user_id from sellers s where s.user_id = @seller_user_id;

-- name: InsertHeldSellerEarning :exec
insert into seller_earnings (order_id, seller_user_id, amount_paisa, status)
values (@order_id, @seller_user_id, @amount_paisa, 'held')
on conflict (order_id) do nothing;

-- name: ReleaseSellerEarning :exec
update seller_earnings set status = 'available', available_at = @available_at, updated_at = now()
where order_id = @order_id and status = 'held';

-- name: RefundSellerEarning :exec
update seller_earnings set status = 'refunded', available_at = null, updated_at = now()
where order_id = @order_id and status = 'held';

-- name: FetchSellerPaymentSummary :one
select
    coalesce((select sum(e.amount_paisa) from seller_earnings e where e.seller_user_id = sqlc.arg(seller_user_id) and e.status = 'held'), 0)::bigint as held_paisa,
    greatest(0, coalesce((select sum(e.amount_paisa) from seller_earnings e where e.seller_user_id = sqlc.arg(seller_user_id) and e.status = 'available'), 0)
        - coalesce((select sum(p.amount_paisa) from seller_payouts p where p.seller_user_id = sqlc.arg(seller_user_id) and p.status in ('requested', 'paid')), 0))::bigint as available_paisa,
    coalesce((select sum(p.amount_paisa) from seller_payouts p where p.seller_user_id = sqlc.arg(seller_user_id) and p.status = 'requested'), 0)::bigint as requested_paisa,
    coalesce((select sum(p.amount_paisa) from seller_payouts p where p.seller_user_id = sqlc.arg(seller_user_id) and p.status = 'paid'), 0)::bigint as paid_paisa;

-- name: InsertSellerPayout :one
-- The destination is snapshotted, not referenced. A seller who edits their bank
-- details after requesting a payout must not be able to redirect the transfer
-- operations is already holding in its queue.
insert into seller_payouts (
    seller_user_id, amount_paisa, destination_kind, destination_account_holder,
    destination_account_identifier, destination_bank_name, destination_masked_identifier
) values (
    @seller_user_id, @amount_paisa, @destination_kind, @destination_account_holder,
    @destination_account_identifier, @destination_bank_name, @destination_masked_identifier
)
returning *;

-- name: ListSellerPayouts :many
select * from seller_payouts where seller_user_id = @seller_user_id order by requested_at desc, id desc;

-- name: ListMaintenancePayouts :many
select * from seller_payouts
where (@status::text = '' or status = @status)
order by case when status = 'requested' then 0 else 1 end, requested_at, id;

-- name: FetchSellerPayoutForUpdate :one
select * from seller_payouts where id = @id for update;

-- name: MarkSellerPayoutPaid :one
update seller_payouts set status = 'paid', manual_reference = @manual_reference,
    note = @note, processed_at = @processed_at, processed_by = @processed_by, updated_at = now()
where id = @id and status = 'requested' returning *;

-- name: MarkSellerPayoutFailed :one
update seller_payouts set status = 'failed', note = @note,
    processed_at = @processed_at, processed_by = @processed_by, updated_at = now()
where id = @id and status = 'requested' returning *;

-- name: InsertBuyerRefund :exec
insert into buyer_refunds (order_id, buyer_user_id, amount_paisa)
values (@order_id, @buyer_user_id, @amount_paisa)
on conflict (order_id) do nothing;

-- name: FetchBuyerRefundByOrder :one
select * from buyer_refunds where order_id = @order_id;

-- name: ListMaintenanceRefunds :many
select * from buyer_refunds
where (@status::text = '' or status = @status)
order by case when status in ('pending', 'failed') then 0 else 1 end, requested_at, id;

-- name: FetchBuyerRefundForUpdate :one
select * from buyer_refunds where id = @id for update;

-- name: MarkBuyerRefundCompleted :one
update buyer_refunds set status = 'completed', manual_reference = @manual_reference,
    note = @note, processed_at = @processed_at, processed_by = @processed_by, updated_at = now()
where id = @id and status in ('pending', 'failed') returning *;

-- name: MarkBuyerRefundFailed :one
update buyer_refunds set status = 'failed', note = @note,
    processed_at = @processed_at, processed_by = @processed_by, updated_at = now()
where id = @id and status = 'pending' returning *;

-- name: FetchSellerPayoutGate :one
-- What RequestPayout has to know inside its own transaction: the full
-- destination to snapshot onto the payout, or nothing if the seller has not set
-- one yet. Left-joined from sellers so a non-seller is a no-row result.
select d.kind                as destination_kind,
       d.account_holder_name as destination_account_holder,
       d.account_identifier  as destination_account_identifier,
       d.bank_name           as destination_bank_name,
       d.masked_identifier   as destination_masked_identifier
from sellers s
         left join payout_destinations d on d.seller_user_id = s.user_id
where s.user_id = @seller_user_id;
