-- Whole-rupee listing prices and durable, API-owned conversational intake.

-- +goose Up
-- +goose StatementBegin
do $$
begin
    if exists (
        select 1 from listing_variant_offers where price_paisa % 100 <> 0
    ) then
        raise exception 'cannot migrate fractional-rupee price_paisa values to whole PKR';
    end if;
end
$$;

alter table listing_variant_offers add column price_pkr bigint;
update listing_variant_offers set price_pkr = price_paisa / 100;
alter table listing_variant_offers
    alter column price_pkr set not null,
    add constraint listing_variant_offers_price_pkr_positive check (price_pkr > 0),
    drop constraint listing_variant_offers_price_positive,
    drop column price_paisa;
create index listing_variant_offers_price_pkr_idx
    on listing_variant_offers (price_pkr, listing_id, variant_id) where active;

alter table attribute_definitions
    add column question text,
    add column allowed_values jsonb not null default '[]'::jsonb,
    add constraint attribute_definitions_allowed_values_array
        check (jsonb_typeof(allowed_values) = 'array');

update attribute_definitions
set question = case key
    when 'brand' then 'What brand is it?'
    when 'construction' then 'Is it stitched or unstitched?'
    when 'size' then 'What size is it?'
    when 'material' then 'What fabric is it made from?'
    when 'color' then 'What colour is it?'
    when 'pieces' then 'How many pieces are included?'
    when 'bust_cm' then 'What is the bust measurement in centimetres?'
    when 'kameez_length_cm' then 'What is the kameez length in centimetres?'
    when 'trouser_length_cm' then 'What is the trouser length in centimetres?'
    when 'collection_year' then 'What year is the collection from?'
    when 'occasions' then 'Which occasions is it suitable for?'
    else 'What is the ' || lower(label_en) || '?'
end;
update attribute_definitions
set allowed_values = '["stitched", "unstitched"]'::jsonb
where key = 'construction';
alter table attribute_definitions alter column question set not null;

create table listing_intake_sessions (
    id              uuid primary key default gen_random_uuid(),
    seller_user_id  uuid        not null references sellers (user_id) on delete cascade,
    category_id     uuid        not null references categories (id) on delete restrict,
    fields          jsonb       not null default '{}'::jsonb,
    state_version   integer     not null default 0 constraint listing_intake_state_version_non_negative check (state_version >= 0),
    next_turn_seq   integer     not null default 1 constraint listing_intake_next_turn_positive check (next_turn_seq > 0),
    status          text        not null default 'active'
                                constraint listing_intake_status_known check (status in ('active', 'ready')),
    created_at      timestamptz not null default now(),
    updated_at      timestamptz not null default now(),
    unique (id, seller_user_id)
);

create index listing_intake_sessions_seller_updated_idx
    on listing_intake_sessions (seller_user_id, updated_at desc, id);

create table listing_intake_turns (
    session_id          uuid        not null references listing_intake_sessions (id) on delete cascade,
    turn_seq            integer     not null constraint listing_intake_turn_seq_positive check (turn_seq > 0),
    message_id          uuid        not null,
    seller_text         text,
    media_ids           uuid[]      not null default '{}',
    confirm_fields      text[]      not null default '{}',
    status              text        not null default 'pending'
                                    constraint listing_intake_turn_status_known check (status in ('pending', 'completed', 'failed')),
    based_on_version    integer     not null,
    request_snapshot    jsonb       not null,
    result              jsonb,
    error_code          text,
    started_at          timestamptz not null default now(),
    completed_at        timestamptz,
    primary key (session_id, turn_seq),
    unique (session_id, message_id),
    constraint listing_intake_turn_has_content
        check (nullif(btrim(seller_text), '') is not null or cardinality(media_ids) > 0)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table if exists listing_intake_turns;
drop table if exists listing_intake_sessions;
alter table attribute_definitions drop constraint if exists attribute_definitions_allowed_values_array;
alter table attribute_definitions drop column if exists allowed_values;
alter table attribute_definitions drop column if exists question;

alter table listing_variant_offers add column price_paisa bigint;
update listing_variant_offers set price_paisa = price_pkr * 100;
alter table listing_variant_offers
    alter column price_paisa set not null,
    add constraint listing_variant_offers_price_positive check (price_paisa > 0),
    drop constraint listing_variant_offers_price_pkr_positive,
    drop column price_pkr;
create index listing_variant_offers_price_idx
    on listing_variant_offers (price_paisa, listing_id, variant_id) where active;
-- +goose StatementEnd
