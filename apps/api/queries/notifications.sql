-- name: InsertNotification :one
insert into notifications (
    recipient_user_id, kind, title, body, resource_kind, resource_id, destination, deduplication_key
) values (
    @recipient_user_id, @kind, @title, @body, @resource_kind, @resource_id, @destination, @deduplication_key
)
on conflict (deduplication_key) do update set deduplication_key = excluded.deduplication_key
returning *;

-- name: ListNotifications :many
select * from notifications
where recipient_user_id = @recipient_user_id
order by created_at desc, id desc
limit @page_limit;

-- name: CountUnreadNotifications :one
select count(*) from notifications
where recipient_user_id = @recipient_user_id and read_at is null;

-- name: MarkNotificationRead :one
update notifications
set read_at = coalesce(read_at, @read_at)
where id = @id and recipient_user_id = @recipient_user_id
returning *;

-- name: MarkAllNotificationsRead :exec
update notifications
set read_at = @read_at
where recipient_user_id = @recipient_user_id and read_at is null;
