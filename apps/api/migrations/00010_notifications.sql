-- Durable in-app notifications are the source of truth. Redis carries only
-- live hints for connected browsers; reconnecting clients always recover here.

-- +goose Up
-- +goose StatementBegin
create table notifications (
    id                  uuid        primary key default gen_random_uuid(),
    recipient_user_id   uuid        not null references users (id) on delete cascade,
    kind                text        not null,
    title               text        not null,
    body                text        not null,
    resource_kind       text        not null constraint notifications_resource_known
                                    check (resource_kind in ('negotiation', 'listing', 'order')),
    resource_id         uuid        not null,
    destination         text        not null constraint notifications_destination_relative
                                    check (destination ~ '^/[a-z0-9/_-]+$'),
    deduplication_key   text        not null unique,
    read_at             timestamptz,
    created_at          timestamptz not null default now()
);

create index notifications_recipient_timeline_idx
    on notifications (recipient_user_id, created_at desc, id desc);
create index notifications_recipient_unread_idx
    on notifications (recipient_user_id, created_at desc, id desc)
    where read_at is null;

alter table negotiations drop constraint negotiations_status_known;
alter table negotiations add constraint negotiations_status_known check (
    status in ('active', 'accepted', 'rejected', 'withdrawn', 'expired', 'purchased', 'unavailable')
);
alter table negotiation_offers drop constraint negotiation_offers_status_known;
alter table negotiation_offers add constraint negotiation_offers_status_known check (
    status in ('pending', 'accepted', 'rejected', 'withdrawn', 'superseded', 'expired', 'checkout_pending', 'purchased', 'unavailable')
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
alter table negotiation_offers drop constraint negotiation_offers_status_known;
alter table negotiation_offers add constraint negotiation_offers_status_known check (
    status in ('pending', 'accepted', 'rejected', 'withdrawn', 'superseded', 'expired', 'checkout_pending', 'purchased')
);
alter table negotiations drop constraint negotiations_status_known;
alter table negotiations add constraint negotiations_status_known check (
    status in ('active', 'accepted', 'rejected', 'withdrawn', 'expired', 'purchased')
);
drop table if exists notifications;
-- +goose StatementEnd
