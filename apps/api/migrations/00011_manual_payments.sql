-- Manual money operations. Payment execution remains outside Preloved, while
-- every seller earning, payout request, and buyer refund is durable here.

-- +goose Up
-- +goose StatementBegin
alter table orders drop constraint orders_status_known;
alter table orders add constraint orders_status_known check (status in (
    'pending_payment', 'paid', 'fulfilment_planned', 'in_transit', 'delivered',
    'completed', 'disputed', 'refund_pending', 'refunded', 'payment_failed', 'cancelled'
));

create table seller_earnings (
    order_id       uuid primary key references orders (id) on delete restrict,
    seller_user_id uuid not null references sellers (user_id) on delete restrict,
    amount_paisa   bigint not null check (amount_paisa > 0),
    status         text not null check (status in ('held', 'available', 'refunded')),
    created_at     timestamptz not null default now(),
    available_at   timestamptz,
    updated_at     timestamptz not null default now(),
    constraint seller_earnings_available_timestamp check ((status = 'available') = (available_at is not null))
);
create index seller_earnings_seller_status_idx on seller_earnings (seller_user_id, status, created_at);

create table seller_payouts (
    id                uuid primary key default gen_random_uuid(),
    seller_user_id    uuid not null references sellers (user_id) on delete restrict,
    amount_paisa      bigint not null check (amount_paisa > 0),
    status            text not null default 'requested' check (status in ('requested', 'paid', 'failed', 'cancelled')),
    manual_reference  text,
    note              text,
    requested_at      timestamptz not null default now(),
    processed_at      timestamptz,
    processed_by      uuid references users (id) on delete restrict,
    updated_at        timestamptz not null default now(),
    constraint seller_payouts_paid_reference check (status <> 'paid' or manual_reference is not null)
);
create index seller_payouts_queue_idx on seller_payouts (status, requested_at, id);
create index seller_payouts_seller_idx on seller_payouts (seller_user_id, requested_at desc, id desc);

create table buyer_refunds (
    id                uuid primary key default gen_random_uuid(),
    order_id          uuid not null unique references orders (id) on delete restrict,
    buyer_user_id     uuid not null references users (id) on delete restrict,
    amount_paisa      bigint not null check (amount_paisa > 0),
    status            text not null default 'pending' check (status in ('pending', 'completed', 'failed')),
    manual_reference  text,
    note              text,
    requested_at      timestamptz not null default now(),
    processed_at      timestamptz,
    processed_by      uuid references users (id) on delete restrict,
    updated_at        timestamptz not null default now(),
    constraint buyer_refunds_completed_reference check (status <> 'completed' or manual_reference is not null)
);
create index buyer_refunds_queue_idx on buyer_refunds (status, requested_at, id);

insert into seller_earnings (order_id, seller_user_id, amount_paisa, status, available_at)
select id, seller_user_id, item_price_paisa,
       case when status = 'completed' then 'available' else 'held' end,
       case when status = 'completed' then updated_at else null end
from orders
where status in ('paid', 'fulfilment_planned', 'in_transit', 'delivered', 'completed', 'disputed');

insert into seller_earnings (order_id, seller_user_id, amount_paisa, status)
select id, seller_user_id, item_price_paisa, 'refunded'
from orders where status = 'refunded';

insert into buyer_refunds (order_id, buyer_user_id, amount_paisa, status, manual_reference, requested_at, processed_at)
select id, buyer_user_id, total_paisa, 'completed', 'legacy-refund-' || id::text, updated_at, updated_at
from orders where status = 'refunded';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table if exists buyer_refunds;
drop table if exists seller_payouts;
drop table if exists seller_earnings;
alter table orders drop constraint orders_status_known;
alter table orders add constraint orders_status_known check (status in (
    'pending_payment', 'paid', 'fulfilment_planned', 'in_transit', 'delivered',
    'completed', 'disputed', 'refunded', 'payment_failed', 'cancelled'
));
-- +goose StatementEnd
