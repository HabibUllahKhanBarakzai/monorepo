-- Gated cash on delivery. Only the shipping fee is prepaid; collection and RTO
-- are tracked manually because courier integrations are intentionally deferred.

-- +goose Up
-- +goose StatementBegin
alter table sellers alter column cod_enabled set default true;
alter table sellers alter column cod_ceiling_paisa set default 10000000;
update sellers set cod_enabled = true, cod_ceiling_paisa = 10000000 where not cod_enabled;
update sellers set cod_ceiling_paisa = 10000000 where cod_ceiling_paisa = 0;

alter table listings add column cod_enabled boolean not null default true;

alter table orders drop constraint orders_payment_method_known;
alter table orders add constraint orders_payment_method_known check (payment_method in ('card', 'wallet', 'cod'));
alter table orders drop constraint orders_status_known;
alter table orders add constraint orders_status_known check (status in (
    'pending_payment', 'paid', 'cod_confirmed', 'fulfilment_planned', 'in_transit', 'delivered',
    'completed', 'disputed', 'refund_pending', 'refunded', 'returned', 'payment_failed', 'cancelled'
));

create table order_cod_records (
    order_id                 uuid primary key references orders (id) on delete restrict,
    advance_paisa            bigint not null check (advance_paisa > 0),
    amount_due_paisa         bigint not null check (amount_due_paisa > 0),
    buyer_trust_ceiling_paisa bigint not null check (buyer_trust_ceiling_paisa > 0),
    seller_ceiling_paisa     bigint not null check (seller_ceiling_paisa > 0),
    status                   text not null default 'advance_pending'
                             check (status in ('advance_pending', 'confirmed', 'collected', 'returned')),
    collection_reference     text,
    confirmed_at             timestamptz,
    collected_at             timestamptz,
    returned_at              timestamptz,
    return_reason            text,
    updated_at               timestamptz not null default now(),
    constraint order_cod_collection_complete check (
        status <> 'collected' or (collection_reference is not null and collected_at is not null)
    ),
    constraint order_cod_return_complete check (
        status <> 'returned' or (return_reason is not null and returned_at is not null)
    )
);
create index order_cod_operations_idx on order_cod_records (status, updated_at, order_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table if exists order_cod_records;
alter table orders drop constraint orders_status_known;
alter table orders add constraint orders_status_known check (status in (
    'pending_payment', 'paid', 'fulfilment_planned', 'in_transit', 'delivered',
    'completed', 'disputed', 'refund_pending', 'refunded', 'payment_failed', 'cancelled'
));
alter table orders drop constraint orders_payment_method_known;
alter table orders add constraint orders_payment_method_known check (payment_method in ('card', 'wallet'));
alter table listings drop column cod_enabled;
alter table sellers alter column cod_enabled set default false;
alter table sellers alter column cod_ceiling_paisa set default 0;
-- +goose StatementEnd
