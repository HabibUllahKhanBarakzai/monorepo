-- Order workspaces need an immutable item snapshot, a fulfilment plan, and a
-- protected post-delivery dispute. These records survive listing edits.

-- +goose Up
-- +goose StatementBegin
alter table orders drop constraint orders_status_known;
alter table orders add constraint orders_status_known check (status in (
    'pending_payment', 'paid', 'fulfilment_planned', 'in_transit', 'delivered',
    'completed', 'disputed', 'refunded', 'payment_failed', 'cancelled'
));

alter table orders add column item_title text;
alter table orders add column variant_name text;

update orders o
set item_title = p.title,
    variant_name = pv.name
from listings l
join products p on p.id = l.product_id
join product_variants pv on pv.product_id = p.id
where o.listing_id = l.id and o.variant_id = pv.id;

update orders set item_title = 'Purchased item' where item_title is null;
update orders set variant_name = 'Default' where variant_name is null;
alter table orders alter column item_title set not null;
alter table orders alter column variant_name set not null;

create table order_fulfilments (
    order_id               uuid        primary key references orders (id) on delete restrict,
    method                 text        not null check (method in ('dropoff', 'courier_pickup', 'self_ship')),
    carrier                text,
    tracking_number        text,
    pickup_window          text,
    handover_reference     text        not null unique,
    delivery_code          text        not null check (delivery_code ~ '^[0-9]{4}$'),
    planned_at             timestamptz not null default now(),
    dispatched_at          timestamptz,
    delivered_at           timestamptz,
    inspection_expires_at  timestamptz,
    updated_at             timestamptz not null default now(),
    constraint self_ship_tracking_required check (
        method <> 'self_ship' or (carrier is not null and tracking_number is not null)
    )
);

create index order_fulfilments_inspection_idx
    on order_fulfilments (inspection_expires_at, order_id)
    where inspection_expires_at is not null;

create table order_disputes (
    id               uuid        primary key default gen_random_uuid(),
    order_id         uuid        not null unique references orders (id) on delete restrict,
    opened_by_user_id uuid       not null references users (id) on delete restrict,
    reason           text        not null check (reason in ('not_as_described', 'damaged', 'missing_pieces', 'authenticity_concern')),
    explanation      text        not null,
    status           text        not null default 'open' check (status in ('open', 'resolved_refund', 'resolved_release', 'withdrawn')),
    resolution_note  text,
    opened_at        timestamptz not null default now(),
    resolved_at      timestamptz,
    updated_at       timestamptz not null default now()
);

create index order_disputes_status_opened_idx on order_disputes (status, opened_at, id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table if exists order_disputes;
drop table if exists order_fulfilments;
alter table orders drop column variant_name;
alter table orders drop column item_title;
alter table orders drop constraint orders_status_known;
alter table orders add constraint orders_status_known check (
    status in ('pending_payment', 'paid', 'payment_failed', 'cancelled')
);
-- +goose StatementEnd
