-- name: InsertOrderReview :one
insert into order_reviews (order_id, reviewer_user_id, seller_user_id, rating, comment, anonymous)
values (@order_id, @reviewer_user_id, @seller_user_id, @rating, @comment, @anonymous)
returning *;

-- name: FetchOrderReview :one
select * from order_reviews where order_id = @order_id;

-- name: FetchSellerReputation :one
select
    (select count(*) from orders o where o.seller_user_id = @seller_user_id and o.status = 'completed')::bigint as items_sold,
    coalesce(avg(r.rating) filter (where r.status = 'published'), 0)::double precision as average_rating,
    count(*) filter (where r.status = 'published')::bigint as review_count,
    count(*) filter (where r.status = 'published' and r.rating = 5)::bigint as rating_5,
    count(*) filter (where r.status = 'published' and r.rating = 4)::bigint as rating_4,
    count(*) filter (where r.status = 'published' and r.rating = 3)::bigint as rating_3,
    count(*) filter (where r.status = 'published' and r.rating = 2)::bigint as rating_2,
    count(*) filter (where r.status = 'published' and r.rating = 1)::bigint as rating_1
from order_reviews r where r.seller_user_id = @seller_user_id;

-- name: FetchPublicSellerProfile :one
select u.id as user_id, u.handle, u.created_at as joined_at, s.kind, s.city,
       s.storefront_name, s.storefront_bio
from users u join sellers s on s.user_id = u.id
where u.handle = @handle and u.deleted_at is null;

-- name: ListPublishedSellerReviews :many
select r.*, o.item_title,
       coalesce(case when r.anonymous then null else reviewer.handle end, '')::text as reviewer_handle
from order_reviews r
join orders o on o.id = r.order_id
join users reviewer on reviewer.id = r.reviewer_user_id
where r.seller_user_id = @seller_user_id and r.status = 'published'
order by r.created_at desc, r.id desc;

-- name: ListMaintenanceReviews :many
select r.*, o.item_title,
       reviewer.handle as reviewer_handle, seller.handle as seller_handle
from order_reviews r
join orders o on o.id = r.order_id
join users reviewer on reviewer.id = r.reviewer_user_id
join users seller on seller.id = r.seller_user_id
where (@status::text = '' or r.status = @status)
order by r.created_at desc, r.id desc;

-- name: FetchReviewForUpdate :one
select * from order_reviews where id = @id for update;

-- name: ModerateReview :one
update order_reviews set status = @status, moderation_note = @moderation_note,
    moderated_by = @moderated_by, moderated_at = @moderated_at, updated_at = now()
where id = @id and status <> @status
returning *;
