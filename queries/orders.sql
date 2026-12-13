-- Session 3: queries for the order transaction. See docs/session-03.md.
-- The order and its items commit together. Copy price_cents from menu_items.
-- Session 6: insert the outbox row in that same transaction.
-- Session 7: CreateOrder uses ON CONFLICT (user_id, idempotency_key) DO NOTHING.
-- Staff commands update status only from the legal previous status.

-- name: CreateOrder :one
insert into orders (user_id, restaurant_id, status, idempotency_key)
values ($1, $2, 'placed', $3)
returning id, user_id, restaurant_id, status, created_at;

-- name: GetMenuItem :one
select id, restaurant_id, price_cents, available
from menu_items
where id = $1;

-- name: CreateOrderItem :exec
insert into order_items (order_id, menu_item_id, qty, price_cents)
values ($1, $2, $3, $4);

-- name: GetOrder :one
select id, user_id, restaurant_id, status, created_at
from orders
where id = $1;
