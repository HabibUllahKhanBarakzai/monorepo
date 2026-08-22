-- Buyer/seller price negotiation is distinct from listing_variant_offers,
-- which remains the inventory and public-price boundary. Proposal history is
-- immutable; state columns identify the one proposal that may be acted on.

-- +goose Up
-- +goose StatementBegin
create table negotiations (
    id                  uuid        primary key default gen_random_uuid(),
    listing_id          uuid        not null,
    variant_id          uuid        not null,
    buyer_user_id       uuid        not null references users (id) on delete restrict,
    seller_user_id      uuid        not null references sellers (user_id) on delete restrict,
    list_price_pkr      bigint      not null check (list_price_pkr > 0),
    status              text        not null default 'active'
                                    constraint negotiations_status_known check (
                                        status in ('active', 'accepted', 'rejected', 'withdrawn', 'expired', 'purchased')
                                    ),
    accepted_offer_id   uuid,
    created_at          timestamptz not null default now(),
    updated_at          timestamptz not null default now(),
    foreign key (listing_id, variant_id)
        references listing_variant_offers (listing_id, variant_id) on delete restrict,
    constraint negotiations_not_self check (buyer_user_id <> seller_user_id)
);

create unique index negotiations_open_buyer_listing_idx
    on negotiations (buyer_user_id, listing_id, variant_id)
    where status in ('active', 'accepted');
create index negotiations_buyer_updated_idx on negotiations (buyer_user_id, updated_at desc, id);
create index negotiations_seller_updated_idx on negotiations (seller_user_id, updated_at desc, id);

create table negotiation_offers (
    id                    uuid        primary key default gen_random_uuid(),
    negotiation_id        uuid        not null references negotiations (id) on delete restrict,
    proposed_by_user_id   uuid        not null references users (id) on delete restrict,
    amount_pkr            bigint      not null check (amount_pkr >= 100),
    status                text        not null default 'pending'
                                      constraint negotiation_offers_status_known check (
                                          status in ('pending', 'accepted', 'rejected', 'withdrawn', 'superseded', 'expired', 'checkout_pending', 'purchased')
                                      ),
    expires_at            timestamptz not null,
    responded_at          timestamptz,
    accepted_expires_at   timestamptz,
    converted_at          timestamptz,
    created_at            timestamptz not null default now(),
    constraint negotiation_offers_response_consistent check (
        (status = 'pending' and responded_at is null)
        or (status <> 'pending' and responded_at is not null)
    ),
    constraint negotiation_offers_acceptance_consistent check (
        status not in ('accepted', 'checkout_pending', 'purchased')
        or accepted_expires_at is not null
    )
);

alter table negotiations
    add constraint negotiations_accepted_offer_fk
    foreign key (accepted_offer_id) references negotiation_offers (id) on delete restrict;

create unique index negotiation_offers_pending_idx
    on negotiation_offers (negotiation_id) where status = 'pending';
create unique index negotiation_offers_accepted_idx
    on negotiation_offers (negotiation_id)
    where status in ('accepted', 'checkout_pending', 'purchased');
create index negotiation_offers_timeline_idx on negotiation_offers (negotiation_id, created_at, id);
create index negotiation_offers_expiry_idx on negotiation_offers (expires_at, id) where status = 'pending';

alter table orders add column negotiation_offer_id uuid
    references negotiation_offers (id) on delete restrict;
create index orders_negotiation_offer_idx on orders (negotiation_offer_id)
    where negotiation_offer_id is not null;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
alter table orders drop column if exists negotiation_offer_id;
alter table negotiations drop constraint if exists negotiations_accepted_offer_fk;
drop table if exists negotiation_offers;
drop table if exists negotiations;
-- +goose StatementEnd
