-- Media -----------------------------------------------------------------------

-- name: InsertMediaAsset :one
insert into media_assets (
    owner_user_id, media_purpose, storage_provider, object_key,
    original_filename, content_type, byte_size, checksum_sha256,
    width_px, height_px
) values (
    @owner_user_id, @media_purpose, @storage_provider, @object_key,
    @original_filename, @content_type, @byte_size, @checksum_sha256,
    @width_px, @height_px
)
returning id, owner_user_id, media_purpose, storage_provider, object_key,
          original_filename, content_type, byte_size, checksum_sha256,
          width_px, height_px, created_at, deleted_at;

-- name: FetchMediaAsset :one
select * from media_assets where id = $1 and deleted_at is null;

-- name: MarkMediaAssetDeleted :exec
update media_assets set deleted_at = now() where id = @id and deleted_at is null;

-- name: FetchOwnedMediaAssets :many
select *
from media_assets
where owner_user_id = @owner_user_id
  and id = any(@ids::uuid[])
  and deleted_at is null
order by created_at, id;

-- name: SoftDeleteUnattachedMediaAsset :one
update media_assets a
set deleted_at = now()
where a.id = @id
  and a.owner_user_id = @owner_user_id
  and a.deleted_at is null
  and not exists (select 1 from listing_media lm where lm.media_id = a.id)
returning a.*;

-- Categories and attributes ---------------------------------------------------

-- name: ListActiveLeafCategories :many
select c.*
from categories c
where c.active
  and not exists (select 1 from categories child where child.parent_id = c.id and child.active)
order by c.sort_order, c.name_en, c.id;

-- name: FetchActiveCategory :one
select * from categories where id = $1 and active;

-- name: ListCategoryAttributeDefinitions :many
select a.*, pta.value_scope, pta.required, pta.sort_order
from category_product_types cpt
join product_types pt on pt.id = cpt.product_type_id and pt.active
join product_type_attributes pta on pta.product_type_id = pt.id
join attribute_definitions a on a.id = pta.attribute_id
where cpt.category_id = $1 and cpt.is_default
order by pta.sort_order, a.key;

-- name: FetchDefaultProductTypeForCategory :one
select pt.*
from category_product_types cpt
join product_types pt on pt.id = cpt.product_type_id
where cpt.category_id = $1 and cpt.is_default and pt.active;

-- Listings --------------------------------------------------------------------

-- name: SellerExists :one
select exists(select 1 from sellers where user_id = $1);

-- name: InsertProduct :one
insert into products (
    product_type_id, category_id, created_by_user_id, title, description
) values (
    @product_type_id, @category_id, @created_by_user_id, @title, @description
)
returning *;

-- name: InsertProductVariant :one
insert into product_variants (
    product_id, name, is_default, track_inventory, sort_order
) values (
    @product_id, @name, @is_default, true, @sort_order
)
returning *;

-- name: InsertListing :one
insert into listings (
    seller_user_id, product_id, kind, flaws, condition_grade, city, cod_enabled
) values (
    @seller_user_id, @product_id, @kind, @flaws, @condition_grade, @city, @cod_enabled
)
returning *;

-- name: InsertListingVariantOffer :one
insert into listing_variant_offers (
    listing_id, product_id, variant_id, price_pkr,
    inventory_mode, quantity_total, quantity_available
) values (
    @listing_id, @product_id, @variant_id, @price_pkr,
    @inventory_mode, @quantity_total, @quantity_available
)
returning *;

-- name: LockOwnedListing :one
select l.id, l.product_id, p.product_type_id, l.version, l.status,
       (select coalesce(sum(o.quantity_reserved), 0)::integer
        from listing_variant_offers o where o.listing_id = l.id) as quantity_reserved
from listings l
join products p on p.id = l.product_id
where l.id = @id and l.seller_user_id = @seller_user_id
for update of l;

-- name: UpdateOwnedListing :one
update listings
set kind = @kind,
    flaws = @flaws,
    condition_grade = @condition_grade,
    city = @city,
    cod_enabled = @cod_enabled,
    version = version + 1,
    updated_at = now()
where id = @id
  and seller_user_id = @seller_user_id
  and version = @expected_version
  and status in ('draft', 'rejected', 'paused')
returning *;

-- name: UpdateProduct :one
update products
set product_type_id = @product_type_id,
    category_id = @category_id,
    title = @title,
    description = @description,
    updated_at = now()
where id = @id
returning *;

-- name: ListLockedListingVariantOffers :many
select o.*, pv.name, pv.sort_order, pv.is_default
from listing_variant_offers o
join product_variants pv on pv.id = o.variant_id
where o.listing_id = $1
order by pv.sort_order, pv.id
for update of o, pv;

-- name: UpdateProductVariant :one
update product_variants
set name = @name,
    is_default = @is_default,
    sort_order = @sort_order,
    updated_at = now()
where id = @id and product_id = @product_id
returning *;

-- name: ClearDefaultProductVariant :exec
update product_variants set is_default = false, updated_at = now()
where product_id = $1 and is_default;

-- name: UpdateListingVariantOffer :one
update listing_variant_offers
set price_pkr = @price_pkr,
    inventory_mode = @inventory_mode,
    quantity_total = @quantity_total,
    quantity_available = @quantity_available,
    active = true,
    updated_at = now()
where listing_id = @listing_id and variant_id = @variant_id
returning *;

-- name: DeleteListingVariantOffer :exec
delete from listing_variant_offers
where listing_id = @listing_id and variant_id = @variant_id and quantity_reserved = 0;

-- name: DeleteProductVariant :exec
delete from product_variants
where product_variants.id = @id and product_variants.product_id = @product_id
  and not exists (select 1 from listing_variant_offers o where o.variant_id = product_variants.id);

-- ReserveListingInventory is the oversell boundary. The guarded update makes
-- two concurrent buyers compete in Postgres rather than both reading the same
-- stale quantity in application memory.
-- name: ReserveListingInventory :one
with reserved as (
    update listing_variant_offers o
    set quantity_available = o.quantity_available - @quantity,
        quantity_reserved = o.quantity_reserved + @quantity,
        updated_at = now()
    from listings candidate
    join product_variants pv on pv.product_id = candidate.product_id and pv.is_default
    where o.listing_id = @id
      and o.variant_id = pv.id
      and candidate.id = o.listing_id
      and candidate.status = 'published'
      and @quantity > 0
      and o.quantity_available >= @quantity
    returning o.inventory_mode
)
update listings l
set status = case when reserved.inventory_mode = 'one_of_one' then 'reserved' else l.status end,
    reserved_at = case when reserved.inventory_mode = 'one_of_one' then now() else l.reserved_at end,
    version = version + 1,
    updated_at = now()
from reserved
where l.id = @id
returning l.id;

-- name: ReleaseListingInventory :one
with released as (
    update listing_variant_offers o
    set quantity_available = o.quantity_available + @quantity,
        quantity_reserved = o.quantity_reserved - @quantity,
        updated_at = now()
    from listings candidate
    join product_variants pv on pv.product_id = candidate.product_id and pv.is_default
    where o.listing_id = @id
      and o.variant_id = pv.id
      and @quantity > 0
      and o.quantity_reserved >= @quantity
    returning o.inventory_mode
)
update listings l
set status = case when released.inventory_mode = 'one_of_one' then 'published' else l.status end,
    reserved_at = case when released.inventory_mode = 'one_of_one' then null else l.reserved_at end,
    version = version + 1,
    updated_at = now()
from released
where l.id = @id
returning l.id;

-- name: FetchOwnedListing :one
select l.id, l.seller_user_id, p.id as product_id, pv.id as variant_id, l.cod_enabled,
       p.product_type_id, p.category_id, l.kind,
       offer.inventory_mode, offer.quantity_total, offer.quantity_available, offer.quantity_reserved,
       l.status, p.title, p.description, l.flaws, l.condition_grade,
       offer.price_pkr, l.city, l.moderation_note, l.version,
       l.submitted_at, l.published_at, l.reserved_at, l.sold_at, l.archived_at,
       l.created_at, l.updated_at,
       c.slug as category_slug, c.name_en as category_name_en, c.name_ur as category_name_ur,
       u.handle as seller_handle, u.created_at as seller_joined_at,
       s.kind as seller_kind, s.storefront_name as seller_storefront_name
from listings l
join products p on p.id = l.product_id
join users u on u.id = l.seller_user_id and u.deleted_at is null
join sellers s on s.user_id = l.seller_user_id
join product_variants pv on pv.product_id = p.id and pv.is_default
join lateral (
    select min(o.price_pkr)::bigint as price_pkr,
           case when count(*) = 1 and bool_and(o.inventory_mode = 'one_of_one')
                then 'one_of_one' else 'tracked' end as inventory_mode,
           sum(o.quantity_total)::integer as quantity_total,
           sum(o.quantity_available)::integer as quantity_available,
           sum(o.quantity_reserved)::integer as quantity_reserved
    from listing_variant_offers o
    where o.listing_id = l.id and o.active
) offer on true
join categories c on c.id = p.category_id
where l.id = @id and l.seller_user_id = @seller_user_id;

-- name: FetchPublicListing :one
select l.id, l.seller_user_id, p.id as product_id, pv.id as variant_id, l.cod_enabled,
       p.product_type_id, p.category_id, l.kind,
       offer.inventory_mode, offer.quantity_total, offer.quantity_available, offer.quantity_reserved,
       l.status, p.title, p.description, l.flaws, l.condition_grade,
       offer.price_pkr, l.city, l.version,
       l.submitted_at, l.published_at, l.reserved_at, l.sold_at, l.archived_at,
       l.created_at, l.updated_at,
       c.slug as category_slug, c.name_en as category_name_en, c.name_ur as category_name_ur,
       u.handle as seller_handle, u.created_at as seller_joined_at,
       s.kind as seller_kind, s.storefront_name as seller_storefront_name
from listings l
join products p on p.id = l.product_id
join users u on u.id = l.seller_user_id and u.deleted_at is null
join sellers s on s.user_id = l.seller_user_id
join product_variants pv on pv.product_id = p.id and pv.is_default
join lateral (
    select min(o.price_pkr)::bigint as price_pkr,
           case when count(*) = 1 and bool_and(o.inventory_mode = 'one_of_one')
                then 'one_of_one' else 'tracked' end as inventory_mode,
           sum(o.quantity_total)::integer as quantity_total,
           sum(o.quantity_available)::integer as quantity_available,
           sum(o.quantity_reserved)::integer as quantity_reserved
    from listing_variant_offers o
    where o.listing_id = l.id and o.active
) offer on true
join categories c on c.id = p.category_id
where l.id = $1 and l.status in ('published', 'reserved', 'sold');

-- name: ListPublicListings :many
select l.id, p.title, c.slug as category_slug, c.name_en as category_name_en,
       l.condition_grade, l.city, offer.price_pkr, l.published_at,
       coalesce(brand.value #>> '{}', ''::text)::varchar as brand,
       cover.object_key as cover_object_key
from listings l
join products p on p.id = l.product_id
join categories c on c.id = p.category_id
join lateral (
    select min(o.price_pkr)::bigint as price_pkr
    from listing_variant_offers o
    where o.listing_id = l.id and o.active
) offer on true
left join attribute_definitions brand_attribute
    on brand_attribute.key = 'brand'
left join product_attribute_values brand
    on brand.product_id = p.id and brand.attribute_id = brand_attribute.id
left join listing_media first_media
    on first_media.listing_id = l.id and first_media.sort_order = 0
left join media_assets cover
    on cover.id = first_media.media_id and cover.deleted_at is null
where l.status = 'published'
  and (@category_slug::text = '' or c.slug = @category_slug::text)
  and (@city::text = '' or lower(l.city) = lower(@city::text))
  and (@condition::text = '' or l.condition_grade = @condition::text)
  and (@min_price_pkr::bigint = 0 or offer.price_pkr >= @min_price_pkr::bigint)
  and (@max_price_pkr::bigint = 0 or offer.price_pkr <= @max_price_pkr::bigint)
  and (
      @search_query::text = ''
      or p.title ilike '%' || @search_query::text || '%'
      or c.name_en ilike '%' || @search_query::text || '%'
      or l.city ilike '%' || @search_query::text || '%'
      or coalesce(brand.value #>> '{}', '') ilike '%' || @search_query::text || '%'
      or exists (
          select 1
          from product_attribute_values searchable
          where searchable.product_id = p.id
            and searchable.value::text ilike '%' || @search_query::text || '%'
      )
      or exists (
          select 1
          from product_variants searchable_variant
          join variant_attribute_values searchable
            on searchable.variant_id = searchable_variant.id
          where searchable_variant.product_id = p.id
            and searchable.value::text ilike '%' || @search_query::text || '%'
      )
  )
order by l.published_at desc nulls last, l.id
limit 100;

-- name: ListOwnedListings :many
select l.id, p.title, c.name_en as category_name_en,
       offer.inventory_mode, offer.quantity_available, offer.quantity_total,
       l.status, offer.price_pkr, l.version, l.updated_at,
       cover.id as cover_media_id,
       cover.storage_provider as cover_storage_provider,
       cover.object_key as cover_object_key
from listings l
join products p on p.id = l.product_id
join lateral (
    select min(o.price_pkr)::bigint as price_pkr,
           case when count(*) = 1 and bool_and(o.inventory_mode = 'one_of_one')
                then 'one_of_one' else 'tracked' end as inventory_mode,
           sum(o.quantity_total)::integer as quantity_total,
           sum(o.quantity_available)::integer as quantity_available
    from listing_variant_offers o
    where o.listing_id = l.id and o.active
) offer on true
join categories c on c.id = p.category_id
left join listing_media first_media on first_media.listing_id = l.id and first_media.sort_order = 0
left join media_assets cover on cover.id = first_media.media_id and cover.deleted_at is null
where l.seller_user_id = $1
order by l.updated_at desc, l.id;

-- Moderation -----------------------------------------------------------------

-- name: ListPendingModerationListings :many
select l.id, p.title, c.name_en as category_name_en,
       offer.price_pkr, l.submitted_at, l.updated_at,
       u.id as seller_user_id, u.handle as seller_handle,
       cover.storage_provider as cover_storage_provider,
       cover.object_key as cover_object_key
from listings l
join products p on p.id = l.product_id
join categories c on c.id = p.category_id
join users u on u.id = l.seller_user_id and u.deleted_at is null
join lateral (
    select min(o.price_pkr)::bigint as price_pkr
    from listing_variant_offers o
    where o.listing_id = l.id and o.active
) offer on true
left join listing_media first_media on first_media.listing_id = l.id and first_media.sort_order = 0
left join media_assets cover on cover.id = first_media.media_id and cover.deleted_at is null
where l.status = 'pending_moderation'
order by l.submitted_at asc nulls first, l.id
limit 100;

-- name: FetchPendingModerationContext :one
select l.seller_user_id, u.handle as seller_handle, l.submitted_at
from listings l
join users u on u.id = l.seller_user_id and u.deleted_at is null
where l.id = $1 and l.status = 'pending_moderation';

-- name: ModeratePendingListing :one
update listings
set status = @to_status,
    moderation_note = @moderation_note,
    published_at = case when @to_status = 'published' then now() else published_at end,
    version = version + 1,
    updated_at = now()
where id = @id and status = 'pending_moderation'
returning seller_user_id;

-- name: DeleteProductAttributeValues :exec
delete from product_attribute_values where product_id = $1;

-- name: DeleteVariantAttributeValues :exec
delete from variant_attribute_values where variant_id = $1;

-- name: InsertProductAttributeValue :exec
insert into product_attribute_values (product_id, attribute_id, value)
select @product_id, a.id, @value::jsonb
from attribute_definitions a
join product_type_attributes pta on pta.attribute_id = a.id
where pta.product_type_id = @product_type_id
  and pta.value_scope = 'product'
  and a.key = @attribute_key;

-- name: InsertVariantAttributeValue :exec
insert into variant_attribute_values (variant_id, attribute_id, value)
select @variant_id, a.id, @value::jsonb
from attribute_definitions a
join product_type_attributes pta on pta.attribute_id = a.id
where pta.product_type_id = @product_type_id
  and pta.value_scope = 'variant'
  and a.key = @attribute_key;

-- name: ListListingAttributeValues :many
select combined.key, combined.label_en, combined.label_ur,
       combined.value_kind, combined.unit, combined.value
from (
    select a.key, a.label_en, a.label_ur, a.value_kind, a.unit, pav.value
    from listings l
    join product_attribute_values pav on pav.product_id = l.product_id
    join attribute_definitions a on a.id = pav.attribute_id
    where l.id = $1
    union all
    select a.key, a.label_en, a.label_ur, a.value_kind, a.unit, vav.value
    from listings l
    join product_variants pv on pv.product_id = l.product_id and pv.is_default
    join variant_attribute_values vav on vav.variant_id = pv.id
    join attribute_definitions a on a.id = vav.attribute_id
    where l.id = $1
) combined
order by combined.key;

-- name: ListListingVariants :many
select pv.id, pv.name, pv.is_default, pv.sort_order,
       o.price_pkr, o.inventory_mode, o.quantity_total,
       o.quantity_available, o.quantity_reserved
from listing_variant_offers o
join product_variants pv on pv.id = o.variant_id
where o.listing_id = $1 and o.active
order by pv.sort_order, pv.id;

-- name: ListVariantAttributeValues :many
select a.key, a.label_en, a.label_ur, a.value_kind, a.unit, v.value
from variant_attribute_values v
join attribute_definitions a on a.id = v.attribute_id
where v.variant_id = $1
order by a.key;

-- name: DeleteListingMedia :exec
delete from listing_media where listing_id = $1;

-- name: InsertListingMedia :exec
insert into listing_media (listing_id, media_id, sort_order, alt_text)
values ($1, $2, $3, $4);

-- name: ListListingMedia :many
select m.*, lm.sort_order, lm.alt_text
from listing_media lm
join media_assets m on m.id = lm.media_id
where lm.listing_id = $1 and m.deleted_at is null
order by lm.sort_order, m.id;

-- name: UpdateListingStatus :one
with inventory_updated as (
    update listing_variant_offers i
    set quantity_available = case when @to_status = 'sold' then 0 else i.quantity_available end,
        quantity_reserved = case when @to_status = 'sold' then 0 else i.quantity_reserved end,
        updated_at = now()
    from listings candidate
    where i.listing_id = @id
      and candidate.id = i.listing_id
      and candidate.seller_user_id = @seller_user_id
      and candidate.status = @from_status
    returning i.listing_id
)
update listings l
set status = @to_status,
    submitted_at = case when @to_status = 'pending_moderation' then now() else submitted_at end,
    moderation_note = case when @to_status = 'pending_moderation' then null else moderation_note end,
    published_at = case when @to_status = 'published' then now() else published_at end,
    reserved_at = case when @to_status = 'reserved' then now() else reserved_at end,
    sold_at = case when @to_status = 'sold' then now() else sold_at end,
    archived_at = case when @to_status = 'archived' then now() else archived_at end,
    version = version + 1,
    updated_at = now()
from inventory_updated
where l.id = @id
  and l.seller_user_id = @seller_user_id
  and l.status = @from_status
  and inventory_updated.listing_id = l.id
returning l.id;

-- name: InsertListingStatusEvent :exec
insert into listing_status_events (listing_id, actor_user_id, from_status, to_status, reason)
values ($1, $2, $3, $4, $5);
