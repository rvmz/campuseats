-- +goose Up
create table users (
    id uuid primary key default gen_random_uuid(),
    email text not null unique,
    role text not null check (role in ('student', 'kitchen', 'courier')),
    created_at timestamptz not null default now()
);

create table restaurants (
    id uuid primary key default gen_random_uuid(),
    name text not null,
    campus text not null,
    open boolean not null default true
);

create table menu_items (
    id uuid primary key default gen_random_uuid(),
    restaurant_id uuid not null references restaurants (id),
    name text not null,
    price_cents integer not null check (price_cents >= 0),
    available boolean not null default true
);

create table orders (
    id uuid primary key default gen_random_uuid(),
    user_id uuid not null references users (id),
    restaurant_id uuid not null references restaurants (id),
    status text not null default 'placed' check (status in (
        'placed', 'accepted', 'preparing', 'ready',
        'picked_up', 'delivered', 'rejected', 'cancelled'
    )),
    idempotency_key text,
    created_at timestamptz not null default now()
);

create table order_items (
    order_id uuid not null references orders (id),
    menu_item_id uuid not null references menu_items (id),
    qty integer not null check (qty > 0),
    price_cents integer not null check (price_cents >= 0),
    primary key (order_id, menu_item_id)
);

create table outbox (
    id bigserial primary key,
    aggregate_id uuid not null,
    event_type text not null,
    payload jsonb not null,
    created_at timestamptz not null default now(),
    published_at timestamptz
);

create index orders_user_created on orders (user_id, created_at desc);
create index outbox_unpublished on outbox (created_at) where published_at is null;

-- +goose Down
drop table outbox;
drop table order_items;
drop table orders;
drop table menu_items;
drop table restaurants;
drop table users;


-- Session 3: docs/session-03.md. Replace this file with that schema and apply it with goose.
--
-- Tables: users, restaurants, menu_items, orders, order_items, outbox.
-- Money is integer cents. Copy menu price onto order_items at insert time.
-- orders.status defaults to 'placed' and has a check constraint matching internal/order/status.go.
-- orders.idempotency_key exists now. Session 7 makes it required and unique per user.
-- outbox is inserted in the same transaction as the order (session 6). Do not publish from this file.
--

