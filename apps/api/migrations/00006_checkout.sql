-- Checkout creates a durable order before leaving Preloved. Card and wallet
-- credentials never enter this schema; the hosted provider owns them.

-- +goose Up
-- +goose StatementBegin
create table orders (
    id                       uuid        primary key default gen_random_uuid(),
    buyer_user_id            uuid        not null references users (id) on delete restrict,
    seller_user_id           uuid        not null references sellers (user_id) on delete restrict,
    listing_id               uuid        not null,
    variant_id               uuid        not null,
    status                   text        not null default 'pending_payment'
                                         constraint orders_status_known
                                         check (status in ('pending_payment', 'paid', 'payment_failed', 'cancelled')),
    payment_method           text        not null
                                         constraint orders_payment_method_known
                                         check (payment_method in ('card', 'wallet')),
    delivery_method          text        not null
                                         constraint orders_delivery_method_known
                                         check (delivery_method in ('home_delivery', 'pickup_point')),
    item_price_paisa         bigint      not null constraint orders_item_price_positive check (item_price_paisa > 0),
    delivery_fee_paisa       bigint      not null constraint orders_delivery_fee_non_negative check (delivery_fee_paisa >= 0),
    buyer_protection_paisa   bigint      not null constraint orders_protection_fee_non_negative check (buyer_protection_paisa >= 0),
    total_paisa              bigint      not null constraint orders_total_positive check (total_paisa > 0),
    recipient_first_name     text        not null,
    recipient_last_name      text        not null,
    delivery_address         text        not null,
    delivery_city            text        not null,
    delivery_landmark        text,
    courier_phone            text        not null,
    provider                 text        not null,
    idempotency_key          uuid        not null,
    paid_at                  timestamptz,
    created_at               timestamptz not null default now(),
    updated_at               timestamptz not null default now(),
    unique (buyer_user_id, idempotency_key),
    foreign key (listing_id, variant_id)
        references listing_variant_offers (listing_id, variant_id) on delete restrict,
    constraint orders_not_self_purchase check (buyer_user_id <> seller_user_id),
    constraint orders_total_matches_lines
        check (total_paisa = item_price_paisa + delivery_fee_paisa + buyer_protection_paisa)
);

create index orders_buyer_created_idx on orders (buyer_user_id, created_at desc, id);
create index orders_seller_created_idx on orders (seller_user_id, created_at desc, id);
create index orders_listing_status_idx on orders (listing_id, status, created_at desc);

create table payment_attempts (
    id                    uuid        primary key default gen_random_uuid(),
    order_id              uuid        not null references orders (id) on delete restrict,
    provider              text        not null,
    status                text        not null default 'pending'
                                      constraint payment_attempts_status_known
                                      check (status in ('pending', 'redirect_ready', 'paid', 'failed')),
    provider_reference    text,
    redirect_url          text,
    demo_token_digest     bytea,
    failure_code          text,
    created_at            timestamptz not null default now(),
    updated_at            timestamptz not null default now(),
    unique (order_id, id),
    constraint payment_attempts_redirect_complete
        check (status <> 'redirect_ready' or (provider_reference is not null and redirect_url is not null))
);

create unique index payment_attempts_provider_reference_idx
    on payment_attempts (provider, provider_reference)
    where provider_reference is not null;
create index payment_attempts_order_created_idx on payment_attempts (order_id, created_at desc, id);

create table order_status_events (
    id            bigserial   primary key,
    order_id      uuid        not null references orders (id) on delete restrict,
    from_status   text,
    to_status     text        not null,
    source        text        not null,
    reference     text,
    created_at    timestamptz not null default now()
);

create index order_status_events_order_idx on order_status_events (order_id, id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table if exists order_status_events;
drop table if exists payment_attempts;
drop table if exists orders;
-- +goose StatementEnd
