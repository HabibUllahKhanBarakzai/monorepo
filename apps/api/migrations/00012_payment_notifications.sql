-- Manual payments have their own durable notification resources.

-- +goose Up
-- +goose StatementBegin
alter table notifications drop constraint notifications_resource_known;
alter table notifications add constraint notifications_resource_known
    check (resource_kind in ('negotiation', 'listing', 'order', 'payout', 'refund'));
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
delete from notifications where resource_kind in ('payout', 'refund');
alter table notifications drop constraint notifications_resource_known;
alter table notifications add constraint notifications_resource_known
    check (resource_kind in ('negotiation', 'listing', 'order'));
-- +goose StatementEnd
