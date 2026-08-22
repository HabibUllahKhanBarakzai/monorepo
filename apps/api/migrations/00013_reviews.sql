-- Reviews are transaction-verified: one buyer review per completed order.

-- +goose Up
-- +goose StatementBegin
create table order_reviews (
    id               uuid primary key default gen_random_uuid(),
    order_id         uuid not null unique references orders (id) on delete restrict,
    reviewer_user_id uuid not null references users (id) on delete restrict,
    seller_user_id   uuid not null references sellers (user_id) on delete restrict,
    rating           smallint not null check (rating between 1 and 5),
    comment          text check (comment is null or char_length(comment) between 10 and 1000),
    anonymous        boolean not null default true,
    status           text not null default 'published' check (status in ('published', 'hidden')),
    moderation_note  text,
    moderated_by     uuid references users (id) on delete restrict,
    moderated_at     timestamptz,
    created_at       timestamptz not null default now(),
    updated_at       timestamptz not null default now(),
    constraint order_reviews_parties_differ check (reviewer_user_id <> seller_user_id)
);
create index order_reviews_seller_timeline_idx on order_reviews (seller_user_id, created_at desc, id desc);
create index order_reviews_operations_idx on order_reviews (status, created_at desc, id desc);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table if exists order_reviews;
-- +goose StatementEnd
