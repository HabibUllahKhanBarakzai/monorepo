-- Manual payout readiness: private CNIC review and a seller-owned payout
-- destination. Money still moves outside Preloved; the durable record captures
-- where operations was instructed to send it and what was actually done.

-- +goose Up
-- +goose StatementBegin
create table payout_destinations (
    seller_user_id       uuid primary key references sellers (user_id) on delete restrict,
    kind                 text not null check (kind in ('bank', 'jazzcash', 'easypaisa')),
    account_holder_name  text not null check (char_length(account_holder_name) between 2 and 120),
    account_identifier   text not null check (char_length(account_identifier) between 10 and 34),
    bank_name            text,
    masked_identifier    text not null,
    created_at           timestamptz not null default now(),
    updated_at           timestamptz not null default now(),
    constraint payout_destination_bank_name check ((kind = 'bank') = (bank_name is not null))
);

create table cnic_submissions (
    id                uuid primary key default gen_random_uuid(),
    user_id           uuid not null references sellers (user_id) on delete restrict,
    state             text not null default 'submitted'
                      check (state in ('submitted', 'under_review', 'verified', 'rejected')),
    rejection_reason  text check (rejection_reason is null or rejection_reason in (
                          'illegible', 'expired_card', 'name_mismatch', 'selfie_mismatch',
                          'card_not_held', 'suspected_forgery', 'duplicate_cnic')),
    cnic_fingerprint  bytea not null,
    cnic_last4        text not null check (cnic_last4 ~ '^[0-9]{4}$'),
    submitted_at      timestamptz not null default now(),
    review_started_at timestamptz,
    decided_at        timestamptz,
    decided_by        uuid references users (id) on delete restrict,
    constraint cnic_submission_rejection_reason check ((state = 'rejected') = (rejection_reason is not null))
);
create index cnic_submissions_queue_idx on cnic_submissions (state, submitted_at, id);
create index cnic_submissions_user_idx on cnic_submissions (user_id, submitted_at desc, id desc);
create index cnic_submissions_fingerprint_idx on cnic_submissions (cnic_fingerprint, submitted_at desc);

create table cnic_submission_documents (
    submission_id uuid not null references cnic_submissions (id) on delete restrict,
    kind          text not null check (kind in ('front', 'back', 'held_selfie')),
    media_id      uuid not null unique references media_assets (id) on delete restrict,
    deleted_at    timestamptz,
    primary key (submission_id, kind)
);

create table cnic_document_access_log (
    id            bigserial primary key,
    submission_id uuid not null references cnic_submissions (id) on delete restrict,
    media_id      uuid not null references media_assets (id) on delete restrict,
    viewed_by     uuid not null references users (id) on delete restrict,
    viewed_at     timestamptz not null default now()
);
create index cnic_document_access_submission_idx on cnic_document_access_log (submission_id, viewed_at desc);

alter table cnic_verifications add column current_submission_id uuid references cnic_submissions (id) on delete restrict;
alter table cnic_verifications add column updated_at timestamptz not null default now();

alter table seller_payouts add column destination_kind text
    check (destination_kind is null or destination_kind in ('bank', 'jazzcash', 'easypaisa'));
alter table seller_payouts add column destination_account_holder text;
alter table seller_payouts add column destination_account_identifier text;
alter table seller_payouts add column destination_bank_name text;
alter table seller_payouts add column destination_masked_identifier text;
update seller_payouts set
    destination_kind = 'bank',
    destination_account_holder = 'Legacy payout destination',
    destination_account_identifier = 'legacy-' || id::text,
    destination_bank_name = 'Legacy manual transfer',
    destination_masked_identifier = 'Legacy record';
alter table seller_payouts add constraint seller_payout_destination_snapshot check (
    destination_kind is not null and destination_account_holder is not null and
    destination_account_identifier is not null and destination_masked_identifier is not null and
    ((destination_kind = 'bank') = (destination_bank_name is not null))
);

alter table notifications drop constraint notifications_resource_known;
alter table notifications add constraint notifications_resource_known
    check (resource_kind in ('negotiation', 'listing', 'order', 'payout', 'refund', 'verification'));
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
delete from notifications where resource_kind = 'verification';
alter table notifications drop constraint notifications_resource_known;
alter table notifications add constraint notifications_resource_known
    check (resource_kind in ('negotiation', 'listing', 'order', 'payout', 'refund'));
alter table seller_payouts drop constraint seller_payout_destination_snapshot;
alter table seller_payouts drop column destination_masked_identifier;
alter table seller_payouts drop column destination_bank_name;
alter table seller_payouts drop column destination_account_identifier;
alter table seller_payouts drop column destination_account_holder;
alter table seller_payouts drop column destination_kind;
alter table cnic_verifications drop column updated_at;
alter table cnic_verifications drop column current_submission_id;
drop table cnic_document_access_log;
drop table cnic_submission_documents;
drop table cnic_submissions;
drop table payout_destinations;
-- +goose StatementEnd
