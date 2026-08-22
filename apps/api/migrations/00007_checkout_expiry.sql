-- Hosted payment can be abandoned. Reservations therefore expire without any
-- provider callback, so one closed tab cannot hide a one-of-one item forever.

-- +goose Up
-- +goose StatementBegin
alter table orders add column payment_expires_at timestamptz;
update orders set payment_expires_at = created_at + interval '15 minutes';
alter table orders alter column payment_expires_at set not null;

create index orders_pending_expiry_idx
    on orders (payment_expires_at, id)
    where status = 'pending_payment';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop index if exists orders_pending_expiry_idx;
alter table orders drop column payment_expires_at;
-- +goose StatementEnd
