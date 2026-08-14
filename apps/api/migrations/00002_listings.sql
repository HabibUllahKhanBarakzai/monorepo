-- One-of-one resale listings, their flexible fashion attributes, and media.
--
-- The shape borrows Saleor's durable separation of category, product data,
-- attributes and ordered media, but deliberately has no variant or channel
-- layer. A preloved outfit is one physical item; pretending it is a catalogue
-- product with one variant adds joins without adding a business capability.

-- +goose Up
-- +goose StatementBegin
create table categories (
    id          uuid primary key default gen_random_uuid(),
    parent_id   uuid references categories (id),
    slug        text        not null unique
                            constraint categories_slug_shape
                            check (slug ~ '^[a-z0-9-]{2,64}$'),
    name_en     text        not null,
    name_ur     text        not null,
    sort_order  integer     not null default 0,
    active      boolean     not null default true,
    created_at  timestamptz not null default now(),
    updated_at  timestamptz not null default now()
);

create index categories_parent_order_idx on categories (parent_id, sort_order, id);
-- +goose StatementEnd

-- +goose StatementBegin
insert into categories (slug, name_en, name_ur, sort_order) values
    ('womens-fashion', 'Women''s fashion', 'خواتین کے ملبوسات', 10);

insert into categories (parent_id, slug, name_en, name_ur, sort_order)
select id, child.slug, child.name_en, child.name_ur, child.sort_order
from categories root
cross join (values
    ('formal-wear', 'Formal & occasion wear', 'فارمل اور تقریباتی لباس', 10),
    ('designer-lawn', 'Designer lawn', 'ڈیزائنر لان', 20),
    ('bridal-wear', 'Bridal wear', 'عروسی لباس', 30),
    ('unstitched-fabric', 'Unstitched fabric', 'ان سلا کپڑا', 40)
) as child(slug, name_en, name_ur, sort_order)
where root.slug = 'womens-fashion';
-- +goose StatementEnd

-- Attribute definitions are data, not columns. Adding a category-specific
-- question later is an insert and a form-registry change, not a table rewrite.
-- Values remain typed JSON so numbers stay numbers and multi-select remains an
-- array; the domain validates each value against value_kind before persistence.
-- +goose StatementBegin
create table listing_attribute_definitions (
    id          uuid primary key default gen_random_uuid(),
    key         text        not null unique
                            constraint listing_attributes_key_shape
                            check (key ~ '^[a-z][a-z0-9_]{1,63}$'),
    label_en    text        not null,
    label_ur    text        not null,
    value_kind  text        not null
                            constraint listing_attributes_value_kind_known
                            check (value_kind in ('text', 'integer', 'decimal', 'boolean', 'text_list')),
    unit        text,
    facetable   boolean     not null default false,
    created_at  timestamptz not null default now()
);

create table category_listing_attributes (
    category_id uuid    not null references categories (id) on delete cascade,
    attribute_id uuid   not null references listing_attribute_definitions (id) on delete cascade,
    required    boolean not null default false,
    sort_order  integer not null default 0,
    primary key (category_id, attribute_id)
);
-- +goose StatementEnd

-- +goose StatementBegin
insert into listing_attribute_definitions (key, label_en, label_ur, value_kind, unit, facetable) values
    ('brand', 'Brand', 'برانڈ', 'text', null, true),
    ('construction', 'Stitched or unstitched', 'سلا ہوا یا ان سلا', 'text', null, true),
    ('size', 'Size', 'سائز', 'text', null, true),
    ('material', 'Fabric', 'کپڑا', 'text', null, true),
    ('color', 'Colour', 'رنگ', 'text', null, true),
    ('pieces', 'Number of pieces', 'حصوں کی تعداد', 'integer', null, true),
    ('bust_cm', 'Bust', 'چھاتی', 'decimal', 'cm', false),
    ('kameez_length_cm', 'Kameez length', 'قمیض کی لمبائی', 'decimal', 'cm', false),
    ('trouser_length_cm', 'Trouser length', 'شلوار کی لمبائی', 'decimal', 'cm', false),
    ('collection_year', 'Collection year', 'کلیکشن کا سال', 'integer', null, true),
    ('occasions', 'Occasions', 'تقریبات', 'text_list', null, true);

insert into category_listing_attributes (category_id, attribute_id, required, sort_order)
select c.id,
       a.id,
       a.key in ('construction', 'material', 'color'),
       row_number() over (order by a.created_at, a.key) * 10
from categories c
cross join listing_attribute_definitions a
where c.parent_id is not null;
-- +goose StatementEnd

-- Media identity is provider-neutral. Only provider + object_key are durable;
-- URLs are resolved by the active adapter so changing a CDN does not rewrite
-- every listing row.
-- +goose StatementBegin
create table media_assets (
    id                uuid primary key default gen_random_uuid(),
    owner_user_id     uuid        not null references users (id),
    media_purpose     text        not null
                                  constraint media_assets_purpose_known
                                  check (media_purpose in ('listing', 'profile', 'verification')),
    storage_provider  text        not null
                                  constraint media_assets_provider_known
                                  check (storage_provider in ('local', 's3', 'gcs')),
    object_key        text        not null unique,
    original_filename text        not null,
    content_type      text        not null,
    byte_size         bigint      not null constraint media_assets_size_positive check (byte_size > 0),
    checksum_sha256   bytea       not null,
    width_px          integer,
    height_px         integer,
    created_at        timestamptz not null default now(),
    deleted_at        timestamptz,
    constraint media_assets_dimensions_together
        check ((width_px is null) = (height_px is null))
);

create index media_assets_owner_created_idx on media_assets (owner_user_id, created_at desc)
    where deleted_at is null;
-- +goose StatementEnd

-- +goose StatementBegin
create table listings (
    id              uuid primary key default gen_random_uuid(),
    seller_user_id  uuid        not null references sellers (user_id),
    category_id     uuid        not null references categories (id),
    kind            text        not null default 'single'
                                constraint listings_kind_known
                                check (kind in ('single', 'bundle')),
    inventory_mode  text        not null default 'one_of_one'
                                constraint listings_inventory_mode_known
                                check (inventory_mode in ('one_of_one', 'tracked')),
    quantity_total     integer  not null default 1,
    quantity_available integer  not null default 1,
    quantity_reserved  integer  not null default 0,
    status          text        not null default 'draft'
                                constraint listings_status_known
                                check (status in (
                                    'draft', 'pending_moderation', 'published', 'paused',
                                    'reserved', 'sold', 'rejected', 'archived')),
    title           text        not null,
    description     text        not null default '',
    flaws           text        not null default '',
    condition_grade text        not null
                                constraint listings_condition_known
                                check (condition_grade in ('new_with_tags', 'like_new', 'good', 'fair')),
    price_paisa     bigint      not null
                                constraint listings_price_positive check (price_paisa > 0),
    city            text        not null,
    moderation_note text,
    version         integer     not null default 1 constraint listings_version_positive check (version > 0),
    submitted_at    timestamptz,
    published_at    timestamptz,
    reserved_at     timestamptz,
    sold_at         timestamptz,
    archived_at     timestamptz,
    created_at      timestamptz not null default now(),
    updated_at      timestamptz not null default now(),
    constraint listings_inventory_non_negative
        check (quantity_total > 0 and quantity_available >= 0 and quantity_reserved >= 0)
    , constraint listings_inventory_balanced
        check (quantity_available + quantity_reserved <= quantity_total)
    , constraint listings_one_of_one_quantity
        check (inventory_mode = 'tracked' or (
            quantity_total = 1 and quantity_available <= 1 and quantity_reserved <= 1
        ))
);

create index listings_seller_status_updated_idx on listings (seller_user_id, status, updated_at desc);
create index listings_public_browse_idx on listings (category_id, published_at desc, id)
    where status = 'published';
create index listings_price_idx on listings (price_paisa, id) where status = 'published';
-- +goose StatementEnd

-- +goose StatementBegin
create table listing_attribute_values (
    listing_id   uuid        not null references listings (id) on delete cascade,
    attribute_id uuid        not null references listing_attribute_definitions (id),
    value        jsonb       not null,
    updated_at   timestamptz not null default now(),
    primary key (listing_id, attribute_id)
);

create index listing_attribute_values_filter_idx on listing_attribute_values using gin (value);

create table listing_media (
    listing_id uuid    not null references listings (id) on delete cascade,
    media_id   uuid    not null references media_assets (id),
    sort_order integer not null constraint listing_media_order_range check (sort_order between 0 and 7),
    alt_text   text    not null default '',
    primary key (listing_id, media_id),
    unique (listing_id, sort_order),
    unique (media_id)
);
-- +goose StatementEnd

-- Every transition is an append-only fact. The listing row answers "what is it
-- now?"; this table answers "who changed it, from what, and when?".
-- +goose StatementBegin
create table listing_status_events (
    id          bigserial primary key,
    listing_id  uuid        not null references listings (id) on delete cascade,
    actor_user_id uuid      not null references users (id),
    from_status text,
    to_status   text        not null,
    reason      text,
    created_at  timestamptz not null default now()
);

create index listing_status_events_listing_idx on listing_status_events (listing_id, id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table if exists listing_status_events;
drop table if exists listing_media;
drop table if exists listing_attribute_values;
drop table if exists listings;
drop table if exists media_assets;
drop table if exists category_listing_attributes;
drop table if exists listing_attribute_definitions;
drop table if exists categories;
-- +goose StatementEnd
