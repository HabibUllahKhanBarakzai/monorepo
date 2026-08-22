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
insert into seller_payouts (seller_user_id, amount_paisa)
values (@seller_user_id, @amount_paisa)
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
