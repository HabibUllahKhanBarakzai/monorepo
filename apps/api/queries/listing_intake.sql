-- Listing-intake sessions -----------------------------------------------------

-- name: CreateListingIntakeSession :one
insert into listing_intake_sessions (seller_user_id, category_id)
select @seller_user_id, c.id
from categories c
join sellers s on s.user_id = @seller_user_id
where c.id = @category_id and c.active
returning *;

-- name: FetchOwnedListingIntakeSession :one
select *
from listing_intake_sessions
where id = @id and seller_user_id = @seller_user_id;

-- name: LockOwnedListingIntakeSession :one
select *
from listing_intake_sessions
where id = @id and seller_user_id = @seller_user_id
for update;

-- name: PrepareListingIntakeSession :one
update listing_intake_sessions
set fields = @fields,
    state_version = state_version + 1,
    updated_at = now()
where id = @id
  and seller_user_id = @seller_user_id
  and state_version = @expected_version
  and next_turn_seq = @expected_turn_seq
returning *;

-- name: CompleteListingIntakeSessionTurn :one
update listing_intake_sessions
set fields = @fields,
    state_version = state_version + 1,
    next_turn_seq = next_turn_seq + 1,
    status = @status,
    updated_at = now()
where id = @id
  and seller_user_id = @seller_user_id
  and state_version = @expected_version
  and next_turn_seq = @expected_turn_seq
returning *;

-- Listing-intake turns --------------------------------------------------------

-- name: InsertListingIntakeTurn :one
insert into listing_intake_turns (
    session_id, turn_seq, message_id, seller_text, media_ids,
    confirm_fields, based_on_version, request_snapshot
) values (
    @session_id, @turn_seq, @message_id, @seller_text, @media_ids,
    @confirm_fields, @based_on_version, @request_snapshot
)
returning *;

-- name: FetchListingIntakeTurn :one
select *
from listing_intake_turns
where session_id = @session_id and turn_seq = @turn_seq;

-- name: ListCompletedOwnedListingIntakeTurns :many
select t.*
from listing_intake_turns t
join listing_intake_sessions s on s.id = t.session_id
where t.session_id = @session_id
  and s.seller_user_id = @seller_user_id
  and t.status = 'completed'
order by t.turn_seq;

-- name: RestartFailedListingIntakeTurn :one
update listing_intake_turns
set status = 'pending', error_code = null, result = null,
    started_at = now(), completed_at = null
where session_id = @session_id and turn_seq = @turn_seq and status = 'failed'
returning *;

-- name: RestartStaleListingIntakeTurn :one
update listing_intake_turns
set started_at = now()
where session_id = @session_id and turn_seq = @turn_seq and status = 'pending'
  and started_at < @stale_before
returning *;

-- name: CompleteListingIntakeTurn :one
update listing_intake_turns
set status = 'completed', result = @result, error_code = null, completed_at = now()
where session_id = @session_id and turn_seq = @turn_seq and status = 'pending'
returning *;

-- name: FailListingIntakeTurn :one
update listing_intake_turns
set status = 'failed', result = @result, error_code = @error_code, completed_at = now()
where session_id = @session_id and turn_seq = @turn_seq and status = 'pending'
returning *;
