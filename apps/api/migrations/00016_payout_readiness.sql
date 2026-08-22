-- Manual payout readiness: a seller-owned payout destination, and the immutable
-- snapshot of it that a requested payout carries.
--
-- Money still moves outside Preloved. What is durable here is where operations
-- was instructed to send it and what was actually done.

-- +goose Up
-- +goose StatementBegin

-- One destination per seller. Replacing it overwrites this row, which is why a
-- payout request snapshots the values instead of referencing them: editing a
-- destination must never redirect a transfer operations has already been told
-- to make.
create table payout_destinations (
    seller_user_id       uuid primary key references sellers (user_id) on delete restrict,
    kind                 text not null check (kind in ('bank', 'jazzcash', 'easypaisa')),
    account_holder_name  text not null check (char_length(account_holder_name) between 2 and 120),
    account_identifier   text not null check (char_length(account_identifier) between 10 and 34),
    bank_name            text check (bank_name is null or char_length(bank_name) between 2 and 120),
    masked_identifier    text not null check (char_length(masked_identifier) between 4 and 34),
    created_at           timestamptz not null default now(),
    updated_at           timestamptz not null default now(),
    -- A bank transfer needs a bank; a wallet transfer has no bank to name.
    constraint payout_destination_bank_name check ((kind = 'bank') = (bank_name is not null))
);

alter table seller_payouts add column destination_kind text
    check (destination_kind is null or destination_kind in ('bank', 'jazzcash', 'easypaisa'));
alter table seller_payouts add column destination_account_holder text;
alter table seller_payouts add column destination_account_identifier text;
alter table seller_payouts add column destination_bank_name text;
alter table seller_payouts add column destination_masked_identifier text;

-- Payout rows created before destinations existed still have to satisfy the
-- snapshot invariant. They are marked as legacy rather than invented, so an
-- operator reading the queue can tell the difference.
update seller_payouts set
    destination_kind = 'bank',
    destination_account_holder = 'Legacy payout destination',
    destination_account_identifier = 'legacy-' || id::text,
    destination_bank_name = 'Legacy manual transfer',
    destination_masked_identifier = 'Legacy record'
where destination_kind is null;

alter table seller_payouts alter column destination_kind set not null;
alter table seller_payouts alter column destination_account_holder set not null;
alter table seller_payouts alter column destination_account_identifier set not null;
alter table seller_payouts alter column destination_masked_identifier set not null;
alter table seller_payouts add constraint seller_payout_destination_bank_name
    check ((destination_kind = 'bank') = (destination_bank_name is not null));
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
alter table seller_payouts drop constraint seller_payout_destination_bank_name;
alter table seller_payouts drop column destination_masked_identifier;
alter table seller_payouts drop column destination_bank_name;
alter table seller_payouts drop column destination_account_identifier;
alter table seller_payouts drop column destination_account_holder;
alter table seller_payouts drop column destination_kind;
drop table payout_destinations;
-- +goose StatementEnd
