-- name: FetchNegotiableListingForUpdate :one
select l.id as listing_id, pv.id as variant_id, l.seller_user_id,
       p.title, o.price_pkr, o.quantity_available, l.status as listing_status
from listings l
join products p on p.id = l.product_id
join product_variants pv on pv.product_id = p.id and pv.is_default and pv.active
join listing_variant_offers o on o.listing_id = l.id and o.variant_id = pv.id and o.active
where l.id = @listing_id
for update of l, o;

-- name: InsertNegotiation :one
insert into negotiations (
    listing_id, variant_id, buyer_user_id, seller_user_id, list_price_pkr
) values (
    @listing_id, @variant_id, @buyer_user_id, @seller_user_id, @list_price_pkr
)
returning *;

-- name: InsertNegotiationOffer :one
insert into negotiation_offers (
    negotiation_id, proposed_by_user_id, amount_pkr, expires_at
) values (
    @negotiation_id, @proposed_by_user_id, @amount_pkr, @expires_at
)
returning *;

-- name: LockNegotiationForActor :one
select n.*, (l.status = 'published' and inventory.quantity_available > 0) as listing_available
from negotiations n
join listings l on l.id = n.listing_id
join listing_variant_offers inventory on inventory.listing_id = n.listing_id and inventory.variant_id = n.variant_id
where n.id = @id and (n.buyer_user_id = @actor_user_id or n.seller_user_id = @actor_user_id)
for update of n, l, inventory;

-- name: FetchCurrentNegotiationOfferForUpdate :one
select * from negotiation_offers
where negotiation_id = @negotiation_id
  and status in ('pending', 'accepted', 'checkout_pending')
order by created_at desc, id desc
limit 1
for update;

-- name: SupersedeNegotiationOffer :one
update negotiation_offers
set status = 'superseded', responded_at = @responded_at
where id = @id and negotiation_id = @negotiation_id and status = 'pending'
returning *;

-- name: TouchNegotiation :exec
update negotiations set updated_at = @updated_at
where id = @id and status = 'active';

-- name: AcceptNegotiationOffer :one
update negotiation_offers
set status = 'accepted', responded_at = @responded_at,
    accepted_expires_at = @accepted_expires_at
where id = @id and negotiation_id = @negotiation_id and status = 'pending'
returning *;

-- name: AcceptNegotiation :one
update negotiations
set status = 'accepted', accepted_offer_id = @accepted_offer_id, updated_at = @updated_at
where id = @id and status = 'active'
returning *;

-- name: RejectNegotiationOffer :one
update negotiation_offers
set status = 'rejected', responded_at = @responded_at
where id = @id and negotiation_id = @negotiation_id and status = 'pending'
returning *;

-- name: RejectNegotiation :one
update negotiations
set status = 'rejected', updated_at = @updated_at
where id = @id and status = 'active'
returning *;

-- name: WithdrawNegotiationOffer :one
update negotiation_offers
set status = 'withdrawn', responded_at = @responded_at
where id = @id and negotiation_id = @negotiation_id and status = 'pending'
returning *;

-- name: WithdrawNegotiation :one
update negotiations
set status = 'withdrawn', updated_at = @updated_at
where id = @id and status = 'active'
returning *;

-- name: ExpireNegotiationOffer :one
update negotiation_offers
set status = 'expired', responded_at = @responded_at
where id = @id and negotiation_id = @negotiation_id and status = 'pending'
returning *;

-- name: ExpireNegotiation :one
update negotiations
set status = 'expired', updated_at = @updated_at
where id = @id and status in ('active', 'accepted')
returning *;

-- name: ExpireNegotiations :many
with expired_pending as (
    update negotiation_offers o
    set status = 'expired', responded_at = @now
    where o.status = 'pending' and o.expires_at <= @now
    returning o.negotiation_id
), expired_accepted as (
    update negotiation_offers o
    set status = 'expired', responded_at = coalesce(o.responded_at, @now)
    where o.status = 'accepted' and o.accepted_expires_at <= @now
    returning o.negotiation_id
), expired as (
    select negotiation_id from expired_pending
    union
    select negotiation_id from expired_accepted
)
update negotiations n
set status = 'expired', updated_at = @now
from expired
where n.id = expired.negotiation_id and n.status in ('active', 'accepted')
returning n.id, n.buyer_user_id, n.seller_user_id;

-- name: FetchNegotiationForBuyer :one
select n.*, p.title, buyer.handle as buyer_handle, seller.handle as seller_handle,
       current_offer.price_pkr as current_list_price_pkr,
       (l.status = 'published' and current_offer.quantity_available > 0) as listing_available
from negotiations n
join listings l on l.id = n.listing_id
join products p on p.id = l.product_id
join users buyer on buyer.id = n.buyer_user_id
join users seller on seller.id = n.seller_user_id
join listing_variant_offers current_offer
  on current_offer.listing_id = n.listing_id and current_offer.variant_id = n.variant_id
where n.id = @id and n.buyer_user_id = @buyer_user_id;

-- name: FetchNegotiationForSeller :one
select n.*, p.title, buyer.handle as buyer_handle, seller.handle as seller_handle,
       current_offer.price_pkr as current_list_price_pkr,
       (l.status = 'published' and current_offer.quantity_available > 0) as listing_available
from negotiations n
join listings l on l.id = n.listing_id
join products p on p.id = l.product_id
join users buyer on buyer.id = n.buyer_user_id
join users seller on seller.id = n.seller_user_id
join listing_variant_offers current_offer
  on current_offer.listing_id = n.listing_id and current_offer.variant_id = n.variant_id
where n.id = @id and n.seller_user_id = @seller_user_id;

-- name: ListNegotiationsForBuyer :many
select n.*, p.title, buyer.handle as buyer_handle, seller.handle as seller_handle,
       current_offer.price_pkr as current_list_price_pkr,
       (l.status = 'published' and current_offer.quantity_available > 0) as listing_available
from negotiations n
join listings l on l.id = n.listing_id
join products p on p.id = l.product_id
join users buyer on buyer.id = n.buyer_user_id
join users seller on seller.id = n.seller_user_id
join listing_variant_offers current_offer
  on current_offer.listing_id = n.listing_id and current_offer.variant_id = n.variant_id
where n.buyer_user_id = @buyer_user_id
order by n.updated_at desc, n.id;

-- name: ListNegotiationsForSeller :many
select n.*, p.title, buyer.handle as buyer_handle, seller.handle as seller_handle,
       current_offer.price_pkr as current_list_price_pkr,
       (l.status = 'published' and current_offer.quantity_available > 0) as listing_available
from negotiations n
join listings l on l.id = n.listing_id
join products p on p.id = l.product_id
join users buyer on buyer.id = n.buyer_user_id
join users seller on seller.id = n.seller_user_id
join listing_variant_offers current_offer
  on current_offer.listing_id = n.listing_id and current_offer.variant_id = n.variant_id
where n.seller_user_id = @seller_user_id
order by n.updated_at desc, n.id;

-- name: ListNegotiationOffers :many
select * from negotiation_offers
where negotiation_id = @negotiation_id
order by created_at, id;

-- Checkout claims the accepted price with one conditional write. The browser
-- supplies only an opaque offer id; amount, buyer, listing, and expiry are all
-- re-established here under the same transaction that reserves inventory.
-- name: ClaimAcceptedNegotiationOffer :one
update negotiation_offers o
set status = 'checkout_pending', converted_at = @converted_at
from negotiations n
where o.id = @id
  and o.negotiation_id = n.id
  and o.status = 'accepted'
  and o.accepted_expires_at > @converted_at
  and n.status = 'accepted'
  and n.accepted_offer_id = o.id
  and n.buyer_user_id = @buyer_user_id
  and n.listing_id = @listing_id
  and n.variant_id = @variant_id
returning o.*;

-- name: ReleaseCheckoutNegotiationOffer :exec
update negotiation_offers o
set status = case when o.accepted_expires_at > @released_at then 'accepted' else 'expired' end,
    converted_at = null
where o.id = @id and o.status = 'checkout_pending';

-- name: MarkNegotiationOfferPurchased :exec
with purchased_offer as (
    update negotiation_offers o
    set status = 'purchased'
    where o.id = @id and o.status = 'checkout_pending'
    returning o.negotiation_id
)
update negotiations n
set status = 'purchased', updated_at = @purchased_at
from purchased_offer
where n.id = purchased_offer.negotiation_id and n.status = 'accepted';

-- Once payment succeeds, every other live conversation becomes permanently
-- unavailable. A temporary checkout reservation does not run this query.
-- name: CloseCompetingNegotiations :many
with targets as (
    select n.id, n.buyer_user_id
    from negotiations n
    join listings l on l.id = n.listing_id
    where n.listing_id = @listing_id and n.status in ('active', 'accepted') and l.status = 'sold'
    for update of n
), closed_offers as (
    update negotiation_offers o
    set status = 'unavailable', responded_at = @closed_at
    from targets
    where o.negotiation_id = targets.id and o.status in ('pending', 'accepted')
    returning o.negotiation_id
), closed as (
    update negotiations n
    set status = 'unavailable', updated_at = @closed_at
    from targets
    where n.id = targets.id
    returning n.id, n.buyer_user_id
)
select * from closed;
