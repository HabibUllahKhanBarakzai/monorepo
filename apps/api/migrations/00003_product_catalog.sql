-- Separate catalogue identity, purchasable variants, seller offers, and stock.
--
-- Product types own the data schema; categories remain a browsing taxonomy.
-- Every existing listing becomes a product with one default variant, so the
-- common one-of-one seller flow stays simple while later products may add
-- genuine size, colour, or pack variants.

-- +goose Up
-- +goose StatementBegin
create table product_types (
    id                   uuid primary key default gen_random_uuid(),
    slug                 text        not null unique
                                     constraint product_types_slug_shape
                                     check (slug ~ '^[a-z0-9-]{2,64}$'),
    name_en              text        not null,
    name_ur              text        not null,
    kind                 text        not null default 'physical'
                                     constraint product_types_kind_known
                                     check (kind in ('physical', 'digital')),
    shipping_required    boolean     not null default true,
    active               boolean     not null default true,
    created_at           timestamptz not null default now(),
    updated_at           timestamptz not null default now()
);

create table category_product_types (
    category_id     uuid    not null references categories (id) on delete cascade,
    product_type_id uuid    not null references product_types (id) on delete restrict,
    is_default      boolean not null default false,
    primary key (category_id, product_type_id)
);

create unique index category_product_types_one_default_idx
    on category_product_types (category_id) where is_default;

insert into product_types (slug, name_en, name_ur)
values ('apparel', 'Apparel', 'ملبوسات');

insert into category_product_types (category_id, product_type_id, is_default)
select c.id, pt.id, true
from categories c
cross join product_types pt
where pt.slug = 'apparel';
-- +goose StatementEnd

-- +goose StatementBegin
alter table listing_attribute_definitions rename to attribute_definitions;

create table product_type_attributes (
    product_type_id uuid    not null references product_types (id) on delete cascade,
    attribute_id    uuid    not null references attribute_definitions (id) on delete cascade,
    value_scope     text    not null
                            constraint product_type_attributes_scope_known
                            check (value_scope in ('product', 'variant')),
    required        boolean not null default false,
    sort_order      integer not null default 0,
    primary key (product_type_id, attribute_id)
);

insert into product_type_attributes (
    product_type_id, attribute_id, value_scope, required, sort_order
)
select pt.id,
       ca.attribute_id,
       case when a.key in (
           'size', 'color', 'bust_cm', 'kameez_length_cm', 'trouser_length_cm'
       ) then 'variant' else 'product' end,
       bool_or(ca.required),
       min(ca.sort_order)
from category_listing_attributes ca
join attribute_definitions a on a.id = ca.attribute_id
cross join product_types pt
where pt.slug = 'apparel'
group by pt.id, ca.attribute_id, a.key;
-- +goose StatementEnd

-- +goose StatementBegin
create table products (
    id                 uuid primary key default gen_random_uuid(),
    product_type_id    uuid        not null references product_types (id) on delete restrict,
    category_id        uuid        not null references categories (id) on delete restrict,
    created_by_user_id uuid        references users (id) on delete set null,
    title              text        not null,
    description        text        not null default '',
    created_at         timestamptz not null default now(),
    updated_at         timestamptz not null default now(),
    constraint products_category_accepts_type
        foreign key (category_id, product_type_id)
        references category_product_types (category_id, product_type_id)
        on delete restrict
);

create index products_category_updated_idx on products (category_id, updated_at desc, id);
create index products_type_updated_idx on products (product_type_id, updated_at desc, id);

create table product_attribute_values (
    product_id   uuid        not null references products (id) on delete cascade,
    attribute_id uuid        not null references attribute_definitions (id) on delete restrict,
    value        jsonb       not null,
    updated_at   timestamptz not null default now(),
    primary key (product_id, attribute_id)
);

create index product_attribute_values_filter_idx
    on product_attribute_values using gin (value);

create table product_variants (
    id              uuid primary key default gen_random_uuid(),
    product_id      uuid        not null references products (id) on delete cascade,
    sku             text unique,
    name            text        not null default '',
    is_default      boolean     not null default false,
    track_inventory boolean     not null default true,
    sort_order      integer     not null default 0,
    active          boolean     not null default true,
    created_at      timestamptz not null default now(),
    updated_at      timestamptz not null default now()
);

create index product_variants_product_order_idx
    on product_variants (product_id, sort_order, id);
create unique index product_variants_one_default_idx
    on product_variants (product_id) where is_default;

create table variant_attribute_values (
    variant_id   uuid        not null references product_variants (id) on delete cascade,
    attribute_id uuid        not null references attribute_definitions (id) on delete restrict,
    value        jsonb       not null,
    updated_at   timestamptz not null default now(),
    primary key (variant_id, attribute_id)
);

create index variant_attribute_values_filter_idx
    on variant_attribute_values using gin (value);
-- +goose StatementEnd

-- IDs are deliberately reused across the three new tables during backfill.
-- UUID identity is table-scoped, and this makes the migration deterministic.
-- +goose StatementBegin
insert into products (
    id, product_type_id, category_id, created_by_user_id,
    title, description, created_at, updated_at
)
select l.id, pt.id, l.category_id, l.seller_user_id,
       l.title, l.description, l.created_at, l.updated_at
from listings l
cross join product_types pt
where pt.slug = 'apparel';

insert into product_variants (
    id, product_id, name, is_default, track_inventory, created_at, updated_at
)
select l.id, l.id, '', true, true, l.created_at, l.updated_at
from listings l;

insert into product_attribute_values (product_id, attribute_id, value, updated_at)
select lav.listing_id, lav.attribute_id, lav.value, lav.updated_at
from listing_attribute_values lav
join product_type_attributes pta on pta.attribute_id = lav.attribute_id
where pta.value_scope = 'product';

insert into variant_attribute_values (variant_id, attribute_id, value, updated_at)
select lav.listing_id, lav.attribute_id, lav.value, lav.updated_at
from listing_attribute_values lav
join product_type_attributes pta on pta.attribute_id = lav.attribute_id
where pta.value_scope = 'variant';
-- +goose StatementEnd

-- +goose StatementBegin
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
select id, inventory_mode, quantity_total,
       quantity_available, quantity_reserved, updated_at
from listings;

alter table listings add column variant_id uuid;
update listings set variant_id = id;
alter table listings alter column variant_id set not null;
alter table listings add constraint listings_variant_fk
    foreign key (variant_id) references product_variants (id) on delete restrict;

create index listings_variant_updated_idx on listings (variant_id, updated_at desc, id);

drop index listings_public_browse_idx;
drop index listings_price_idx;

alter table listings
    drop column category_id,
    drop column inventory_mode,
    drop column quantity_total,
    drop column quantity_available,
    drop column quantity_reserved,
    drop column title,
    drop column description;

create index listings_public_browse_idx on listings (published_at desc, id)
    where status = 'published';
create index listings_price_idx on listings (price_paisa, id)
    where status = 'published';

drop table listing_attribute_values;
drop table category_listing_attributes;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
create table category_listing_attributes (
    category_id uuid    not null references categories (id) on delete cascade,
    attribute_id uuid   not null references attribute_definitions (id) on delete cascade,
    required    boolean not null default false,
    sort_order  integer not null default 0,
    primary key (category_id, attribute_id)
);

insert into category_listing_attributes (category_id, attribute_id, required, sort_order)
select cpt.category_id, pta.attribute_id, pta.required, pta.sort_order
from category_product_types cpt
join product_type_attributes pta on pta.product_type_id = cpt.product_type_id
where cpt.is_default;

create table listing_attribute_values (
    listing_id   uuid        not null references listings (id) on delete cascade,
    attribute_id uuid        not null references attribute_definitions (id),
    value        jsonb       not null,
    updated_at   timestamptz not null default now(),
    primary key (listing_id, attribute_id)
);

insert into listing_attribute_values (listing_id, attribute_id, value, updated_at)
select l.id, pav.attribute_id, pav.value, pav.updated_at
from listings l
join product_variants pv on pv.id = l.variant_id
join product_attribute_values pav on pav.product_id = pv.product_id
union all
select l.id, vav.attribute_id, vav.value, vav.updated_at
from listings l
join variant_attribute_values vav on vav.variant_id = l.variant_id;

create index listing_attribute_values_filter_idx
    on listing_attribute_values using gin (value);
-- +goose StatementEnd

-- +goose StatementBegin
drop index listings_public_browse_idx;
drop index listings_price_idx;

alter table listings
    add column category_id uuid references categories (id),
    add column inventory_mode text,
    add column quantity_total integer,
    add column quantity_available integer,
    add column quantity_reserved integer,
    add column title text,
    add column description text;

update listings l
set category_id = p.category_id,
    inventory_mode = i.inventory_mode,
    quantity_total = i.quantity_total,
    quantity_available = i.quantity_available,
    quantity_reserved = i.quantity_reserved,
    title = p.title,
    description = p.description
from product_variants pv
join products p on p.id = pv.product_id
, listing_inventory i
where pv.id = l.variant_id
  and i.listing_id = l.id;

alter table listings
    alter column category_id set not null,
    alter column inventory_mode set not null,
    alter column inventory_mode set default 'one_of_one',
    add constraint listings_inventory_mode_known
        check (inventory_mode in ('one_of_one', 'tracked')),
    alter column quantity_total set not null,
    alter column quantity_total set default 1,
    alter column quantity_available set not null,
    alter column quantity_available set default 1,
    alter column quantity_reserved set not null,
    alter column quantity_reserved set default 0,
    alter column title set not null,
    alter column description set not null,
    alter column description set default '',
    add constraint listings_inventory_non_negative
        check (quantity_total > 0 and quantity_available >= 0 and quantity_reserved >= 0),
    add constraint listings_inventory_balanced
        check (quantity_available + quantity_reserved <= quantity_total),
    add constraint listings_one_of_one_quantity
        check (inventory_mode = 'tracked' or (
            quantity_total = 1 and quantity_available <= 1 and quantity_reserved <= 1
        ));

alter table listings drop column variant_id;

create index listings_public_browse_idx on listings (category_id, published_at desc, id)
    where status = 'published';
create index listings_price_idx on listings (price_paisa, id)
    where status = 'published';
-- +goose StatementEnd

-- +goose StatementBegin
drop table listing_inventory;
drop table variant_attribute_values;
drop table product_variants;
drop table product_attribute_values;
drop table products;
drop table product_type_attributes;
drop table category_product_types;
drop table product_types;

alter table attribute_definitions rename to listing_attribute_definitions;
-- +goose StatementEnd
