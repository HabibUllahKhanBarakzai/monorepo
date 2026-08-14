-- A listing is a seller's offer for a product; each purchasable variant carries
-- its own price and stock. This preserves a single listing workspace while
-- allowing real size/colour combinations without duplicating media or status.

-- +goose Up
-- +goose StatementBegin
alter table product_variants
    add constraint product_variants_id_product_unique unique (id, product_id);

alter table listings add column product_id uuid;
update listings l
set product_id = pv.product_id
from product_variants pv
where pv.id = l.variant_id;
alter table listings alter column product_id set not null;
alter table listings add constraint listings_product_fk
    foreign key (product_id) references products (id) on delete restrict;
alter table listings
    add constraint listings_id_product_unique unique (id, product_id);

create table listing_variant_offers (
    listing_id         uuid        not null,
    product_id         uuid        not null,
    variant_id         uuid        not null,
    price_paisa        bigint      not null
                                  constraint listing_variant_offers_price_positive
                                  check (price_paisa > 0),
    inventory_mode     text        not null default 'one_of_one'
                                  constraint listing_variant_offers_mode_known
                                  check (inventory_mode in ('one_of_one', 'tracked')),
    quantity_total     integer     not null default 1,
    quantity_available integer     not null default 1,
    quantity_reserved  integer     not null default 0,
    active             boolean     not null default true,
    created_at         timestamptz not null default now(),
    updated_at         timestamptz not null default now(),
    primary key (listing_id, variant_id),
    foreign key (listing_id, product_id)
        references listings (id, product_id) on delete cascade,
    foreign key (variant_id, product_id)
        references product_variants (id, product_id) on delete restrict,
    constraint listing_variant_offers_non_negative
        check (quantity_total > 0 and quantity_available >= 0 and quantity_reserved >= 0),
    constraint listing_variant_offers_balanced
        check (quantity_available + quantity_reserved <= quantity_total),
    constraint listing_variant_offers_one_of_one
        check (inventory_mode = 'tracked' or (
            quantity_total = 1 and quantity_available <= 1 and quantity_reserved <= 1
        ))
);

insert into listing_variant_offers (
    listing_id, product_id, variant_id, price_paisa, inventory_mode,
    quantity_total, quantity_available, quantity_reserved, updated_at
)
select l.id, l.product_id, l.variant_id, l.price_paisa, i.inventory_mode,
       i.quantity_total, i.quantity_available, i.quantity_reserved, i.updated_at
from listings l
join listing_inventory i on i.listing_id = l.id;

create index listing_variant_offers_price_idx
    on listing_variant_offers (price_paisa, listing_id, variant_id) where active;
create index listing_variant_offers_available_idx
    on listing_variant_offers (listing_id, active, quantity_available, variant_id);
-- +goose StatementEnd

-- +goose StatementBegin
drop index listings_variant_updated_idx;
drop index listings_price_idx;
drop table listing_inventory;
alter table listings drop column variant_id, drop column price_paisa;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
alter table listings add column variant_id uuid;
alter table listings add column price_paisa bigint;

update listings l
set variant_id = selected.variant_id,
    price_paisa = selected.price_paisa
from (
    select distinct on (o.listing_id)
           o.listing_id, o.variant_id, o.price_paisa
    from listing_variant_offers o
    join product_variants pv on pv.id = o.variant_id
    order by o.listing_id, pv.is_default desc, pv.sort_order, pv.id
) selected
where selected.listing_id = l.id;

alter table listings
    alter column variant_id set not null,
    alter column price_paisa set not null,
    add constraint listings_variant_fk
        foreign key (variant_id) references product_variants (id) on delete restrict,
    add constraint listings_price_positive check (price_paisa > 0);

create table listing_inventory (
    listing_id         uuid primary key references listings (id) on delete cascade,
    inventory_mode     text        not null default 'one_of_one'
                               constraint listing_inventory_mode_known
                               check (inventory_mode in ('one_of_one', 'tracked')),
    quantity_total     integer     not null default 1,
    quantity_available integer     not null default 1,
    quantity_reserved  integer     not null default 0,
    updated_at         timestamptz not null default now(),
    constraint listing_inventory_non_negative
        check (quantity_total > 0 and quantity_available >= 0 and quantity_reserved >= 0),
    constraint listing_inventory_balanced
        check (quantity_available + quantity_reserved <= quantity_total),
    constraint listing_inventory_one_of_one_quantity
        check (inventory_mode = 'tracked' or (
            quantity_total = 1 and quantity_available <= 1 and quantity_reserved <= 1
        ))
);

insert into listing_inventory (
    listing_id, inventory_mode, quantity_total,
    quantity_available, quantity_reserved, updated_at
)
select l.id, o.inventory_mode, o.quantity_total,
       o.quantity_available, o.quantity_reserved, o.updated_at
from listings l
join listing_variant_offers o on o.listing_id = l.id and o.variant_id = l.variant_id;

create index listings_variant_updated_idx on listings (variant_id, updated_at desc, id);
create index listings_price_idx on listings (price_paisa, id) where status = 'published';
-- +goose StatementEnd

-- +goose StatementBegin
drop table listing_variant_offers;
alter table listings drop constraint listings_id_product_unique;
alter table listings drop constraint listings_product_fk;
alter table listings drop column product_id;
alter table product_variants drop constraint product_variants_id_product_unique;
-- +goose StatementEnd
