-- name: FetchCheckoutOfferForUpdate :one
select l.id as listing_id, l.seller_user_id, l.status as listing_status, l.cod_enabled as listing_cod_enabled,
       s.cod_enabled as seller_cod_enabled, s.cod_ceiling_paisa as seller_cod_ceiling_paisa,
       p.title, pv.id as variant_id, pv.name as variant_name,
       o.price_pkr, o.inventory_mode, o.quantity_available
from listings l
join sellers s on s.user_id = l.seller_user_id
join products p on p.id = l.product_id
join product_variants pv on pv.product_id = l.product_id and pv.is_default and pv.active
join listing_variant_offers o on o.listing_id = l.id and o.variant_id = pv.id and o.active
where l.id = @listing_id
for update of l, o;

-- name: FetchCODCheckoutOffer :one
select l.id as listing_id, l.seller_user_id, l.status as listing_status, l.cod_enabled as listing_cod_enabled,
       s.cod_enabled as seller_cod_enabled, s.cod_ceiling_paisa as seller_cod_ceiling_paisa,
       o.price_pkr, o.quantity_available
from listings l
join sellers s on s.user_id = l.seller_user_id
join product_variants pv on pv.product_id = l.product_id and pv.is_default and pv.active
join listing_variant_offers o on o.listing_id = l.id and o.variant_id = pv.id and o.active
where l.id = @listing_id;

-- name: CountCompletedPrepaidOrdersForBuyer :one
select count(*)::bigint from orders
where buyer_user_id = @buyer_user_id and status = 'completed' and payment_method in ('card', 'wallet');

-- name: FetchAcceptedCODPrice :one
select offer.amount_pkr
from negotiation_offers offer
join negotiations negotiation on negotiation.id = offer.negotiation_id
where offer.id = @accepted_offer_id
  and negotiation.accepted_offer_id = offer.id
  and negotiation.buyer_user_id = @buyer_user_id
  and negotiation.listing_id = @listing_id
  and negotiation.status = 'accepted'
  and offer.status = 'accepted'
  and offer.accepted_expires_at > @as_of;

-- name: InsertCODRecord :exec
insert into order_cod_records (order_id, advance_paisa, amount_due_paisa, buyer_trust_ceiling_paisa, seller_ceiling_paisa)
values (@order_id, @advance_paisa, @amount_due_paisa, @buyer_trust_ceiling_paisa, @seller_ceiling_paisa);

-- name: FetchCODRecord :one
select * from order_cod_records where order_id = @order_id;

-- name: ConfirmCODAdvance :exec
update order_cod_records set status = 'confirmed', confirmed_at = @confirmed_at, updated_at = now()
where order_id = @order_id and status = 'advance_pending';

-- name: MarkOrderCODConfirmed :one
update orders set status = 'cod_confirmed', paid_at = @paid_at, updated_at = now()
where id = @id and status = 'pending_payment' and payment_method = 'cod'
returning *;

-- name: RecordCODCollection :one
update order_cod_records set status = 'collected', collection_reference = @collection_reference,
    collected_at = @collected_at, updated_at = now()
where order_id = @order_id and status = 'confirmed'
returning *;

-- name: RecordCODReturn :one
update order_cod_records set status = 'returned', return_reason = @return_reason,
    returned_at = @returned_at, updated_at = now()
where order_id = @order_id and status = 'confirmed'
returning *;

-- name: RestoreCapturedInventory :one
with restored as (
    update listing_variant_offers o
    set quantity_available = quantity_available + 1, updated_at = now()
    where o.listing_id = @listing_id and o.variant_id = @variant_id
    returning o.quantity_available
)
update listings l set status = 'published', sold_at = null, reserved_at = null,
    version = version + 1, updated_at = now()
from restored where l.id = @listing_id
returning l.id;

-- name: FetchOrderByIdempotency :one
select * from orders where buyer_user_id = @buyer_user_id and idempotency_key = @idempotency_key;

-- name: InsertOrder :one
insert into orders (
    buyer_user_id, seller_user_id, listing_id, variant_id, status,
    item_title, variant_name,
    payment_method, delivery_method, item_price_paisa, delivery_fee_paisa,
    buyer_protection_paisa, total_paisa, recipient_first_name,
    recipient_last_name, delivery_address, delivery_city, delivery_landmark,
    courier_phone, provider, idempotency_key, payment_expires_at,
    negotiation_offer_id
) values (
    @buyer_user_id, @seller_user_id, @listing_id, @variant_id, 'pending_payment',
    @item_title, @variant_name,
    @payment_method, @delivery_method, @item_price_paisa, @delivery_fee_paisa,
    @buyer_protection_paisa, @total_paisa, @recipient_first_name,
    @recipient_last_name, @delivery_address, @delivery_city, @delivery_landmark,
    @courier_phone, @provider, @idempotency_key, @payment_expires_at,
    @negotiation_offer_id
) returning *;

-- name: InsertPaymentAttempt :one
insert into payment_attempts (order_id, provider)
values (@order_id, @provider)
returning *;

-- name: InsertOrderStatusEvent :exec
insert into order_status_events (order_id, from_status, to_status, source, reference)
values (@order_id, @from_status, @to_status, @source, @reference);

-- name: MarkPaymentRedirectReady :one
update payment_attempts
set status = 'redirect_ready', provider_reference = @provider_reference,
    redirect_url = @redirect_url, demo_token_digest = @demo_token_digest,
    updated_at = now()
where id = @id and status = 'pending'
returning *;

-- name: FetchLatestPaymentAttempt :one
select * from payment_attempts where order_id = @order_id order by created_at desc, id desc limit 1;

-- name: FetchPaymentAttemptForUpdate :one
select * from payment_attempts where id = @id for update;

-- name: FetchOrderForBuyer :one
select * from orders where id = @id and buyer_user_id = @buyer_user_id;

-- name: ListOrdersForBuyer :many
select * from orders where buyer_user_id = @buyer_user_id order by created_at desc, id;

-- name: FetchOrderForSeller :one
select * from orders where id = @id and seller_user_id = @seller_user_id;

-- name: ListOrdersForSeller :many
select * from orders where seller_user_id = @seller_user_id order by created_at desc, id;

-- name: FetchOrderForMaintenance :one
select * from orders where id = @id;

-- name: ListOrdersForMaintenance :many
select * from orders
where (@status::text = '' or status = @status)
order by case when status = 'disputed' then 0 else 1 end, updated_at desc, id;

-- name: FetchOrderFulfilment :one
select * from order_fulfilments where order_id = @order_id;

-- name: UpsertOrderFulfilment :one
insert into order_fulfilments (
    order_id, method, carrier, tracking_number, pickup_window,
    handover_reference, delivery_code
) values (
    @order_id, @method, @carrier, @tracking_number, @pickup_window,
    @handover_reference, @delivery_code
)
on conflict (order_id) do update set
    method = excluded.method,
    carrier = excluded.carrier,
    tracking_number = excluded.tracking_number,
    pickup_window = excluded.pickup_window,
    updated_at = now()
returning *;

-- name: MarkFulfilmentDispatched :exec
update order_fulfilments
set dispatched_at = coalesce(dispatched_at, @dispatched_at), updated_at = now()
where order_id = @order_id;

-- name: MarkFulfilmentDelivered :exec
update order_fulfilments
set delivered_at = coalesce(delivered_at, @delivered_at),
    inspection_expires_at = coalesce(inspection_expires_at, @inspection_expires_at),
    updated_at = now()
where order_id = @order_id;

-- name: ListOrderStatusEvents :many
select * from order_status_events where order_id = @order_id order by id;

-- name: TransitionOrderStatus :one
update orders
set status = @to_status, updated_at = now()
where id = @id and status = @from_status
returning *;

-- name: InsertOrderDispute :one
insert into order_disputes (order_id, opened_by_user_id, reason, explanation)
values (@order_id, @opened_by_user_id, @reason, @explanation)
returning *;

-- name: FetchOrderDispute :one
select * from order_disputes where order_id = @order_id;

-- name: ResolveOrderDispute :one
update order_disputes
set status = @status, resolution_note = @resolution_note,
    resolved_at = @resolved_at, updated_at = now()
where order_id = @order_id and status = 'open'
returning *;

-- name: WithdrawOrderDispute :one
update order_disputes
set status = 'withdrawn', resolved_at = @resolved_at, updated_at = now()
where order_id = @order_id and opened_by_user_id = @opened_by_user_id and status = 'open'
returning *;

-- CompleteInspectionWindows claims delivered orders whose protected window
-- ended without a dispute. SKIP LOCKED keeps the sweep safe across instances.
-- name: CompleteInspectionWindows :exec
with ready as (
    select o.id
    from orders o
    join order_fulfilments f on f.order_id = o.id
    where o.status = 'delivered' and f.inspection_expires_at <= @expired_before
    order by f.inspection_expires_at, o.id
    for update of o skip locked
    limit @batch_limit
), completed as (
    update orders o
    set status = 'completed', updated_at = now()
    from ready
    where o.id = ready.id and o.status = 'delivered'
    returning o.id
), released as (
    update seller_earnings earning
    set status = 'available', available_at = @expired_before, updated_at = now()
    from completed
    where earning.order_id = completed.id and earning.status = 'held'
    returning earning.order_id
)
insert into order_status_events (order_id, from_status, to_status, source)
select id, 'delivered', 'completed', 'inspection_expiry' from completed;

-- name: FetchOrderForUpdate :one
select * from orders where id = @id for update;

-- name: MarkPaymentAttemptPaid :one
update payment_attempts
set status = 'paid', updated_at = now()
where id = @id and status in ('pending', 'redirect_ready')
returning *;

-- name: MarkOrderPaid :one
update orders
set status = 'paid', paid_at = @paid_at, updated_at = now()
where id = @id and status = 'pending_payment'
returning *;

-- name: CaptureOrderInventory :one
with captured as (
    update listing_variant_offers o
    set quantity_reserved = o.quantity_reserved - 1,
        updated_at = now()
    where o.listing_id = @listing_id
      and o.variant_id = @variant_id
      and o.quantity_reserved >= 1
    returning o.inventory_mode, o.quantity_available, o.quantity_reserved
)
update listings l
set status = case
        when captured.inventory_mode = 'one_of_one' then 'sold'
        when captured.quantity_available = 0 and captured.quantity_reserved = 0 then 'sold'
        else l.status
    end,
    sold_at = case
        when captured.inventory_mode = 'one_of_one'
          or (captured.quantity_available = 0 and captured.quantity_reserved = 0)
        then now() else l.sold_at
    end,
    reserved_at = null,
    version = version + 1,
    updated_at = now()
from captured
where l.id = @listing_id
returning l.id;

-- name: MarkPaymentAttemptFailed :exec
update payment_attempts
set status = 'failed', failure_code = @failure_code, updated_at = now()
where id = @id and status in ('pending', 'redirect_ready');

-- name: MarkOrderPaymentFailed :exec
update orders
set status = 'payment_failed', updated_at = now()
where id = @id and status = 'pending_payment';

-- ExpirePendingOrders claims a bounded batch with SKIP LOCKED so every API
-- instance may run the sweep without double-releasing inventory.
-- name: ExpirePendingOrders :exec
with stale as (
    select candidate.id, candidate.listing_id, candidate.variant_id, candidate.negotiation_offer_id
    from orders candidate
    where candidate.status = 'pending_payment' and candidate.payment_expires_at <= @expired_before
    order by candidate.payment_expires_at, candidate.id
    for update skip locked
    limit @batch_limit
), expired as (
    update orders o
    set status = 'cancelled', updated_at = now()
    from stale
    where o.id = stale.id
    returning o.id, o.listing_id, o.variant_id, o.negotiation_offer_id
), failed_attempts as (
    update payment_attempts p
    set status = 'failed', failure_code = 'payment_expired', updated_at = now()
    from expired
    where p.order_id = expired.id and p.status in ('pending', 'redirect_ready')
    returning p.id
), released as (
    update listing_variant_offers offer
    set quantity_available = offer.quantity_available + counts.quantity,
        quantity_reserved = offer.quantity_reserved - counts.quantity,
        updated_at = now()
    from (
        select listing_id, variant_id, count(*)::integer as quantity
        from expired
        group by listing_id, variant_id
    ) counts
    where offer.listing_id = counts.listing_id
      and offer.variant_id = counts.variant_id
      and offer.quantity_reserved >= counts.quantity
    returning offer.listing_id, offer.quantity_available
), restored as (
    update listings listing
    set status = case when released.quantity_available > 0 and listing.status in ('reserved', 'sold') then 'published' else listing.status end,
        reserved_at = case when released.quantity_available > 0 then null else listing.reserved_at end,
        sold_at = case when released.quantity_available > 0 then null else listing.sold_at end,
        version = version + 1,
        updated_at = now()
    from released
    where listing.id = released.listing_id
    returning listing.id
), released_negotiation_offers as (
    update negotiation_offers offer
    set status = case when offer.accepted_expires_at > @expired_before then 'accepted' else 'expired' end,
        converted_at = null
    from expired
    where offer.id = expired.negotiation_offer_id and offer.status = 'checkout_pending'
    returning offer.negotiation_id, offer.status
), expired_negotiations as (
    update negotiations negotiation
    set status = 'expired', updated_at = @expired_before
    from released_negotiation_offers offer
    where negotiation.id = offer.negotiation_id
      and offer.status = 'expired'
      and negotiation.status = 'accepted'
    returning negotiation.id
)
insert into order_status_events (order_id, from_status, to_status, source, reference)
select expired.id, 'pending_payment', 'cancelled', 'payment_expiry', null
from expired;
