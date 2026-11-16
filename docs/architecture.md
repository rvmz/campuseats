# CampusEats architecture

Session 2 fills this in. The write-up is [session-02.md](session-02.md). Later sessions update it when a failure mode gets a mechanism. Do not leave a heading empty.

**IN human language**: 
- Explained in plain human-readble English what project structure should be.
- Translated from (probably, but not guranteed to be assured) Clanker writing? (I HATE READING THAT).


## Context

### Actors in the system.

Three apps sit outside CampusEats: 
    - the student phone, 
    - the kitchen tablet, 
    - and the courier phone. 

Payments are a fake "this order exists" moment. Push notifications are a log line. Maps (presumable you meant GeoMaps such as Google Maps or something similar to that?) are out of scope.

### PIPELINE

- Orders food using "app" and app creates HTTP request to gateway. Waiting required.
- Gateway validated and rate limites requests. Sends order data from HTTP request to order service via gRPC if validation was passed. Waiting required.
- Order service creates entry in data base. Waiting required for entry creation.
- Order announced via Kafka. No waiting is required.
- Announced orders are read "kitchen" and displayed to staff
- Staff makes response request to "complete the order" (Accept, Reject, Ready).
- Events regarding the order are processed by "orders" service.

### Actors

- Clients (Students, Kitchen Staff): Send requests to `Gateway` via **HTTP**
- Gateway: (Service) Does verification of requests and sends messages via **gRPC**
- Order: (Service) Does order processing, creates new orders entry in Database and updates then later on different events. Sends `KAFKA` events to be processed by other services.
- Kitchen: (Service) Consumes events about created orders and pushes log.
- Notifier: (Service) Consumes events about completed orders and pushes log?.


## Containers

CreateOrder:
    - user_id
    - restaurant_id
    - idempotency_key
    - items:
        - menu_item_id
        - quantity

GetOrder:
    - order_id
    - caller_id
    - caller_role

Order:
    - id
    - user_id
    - restaurant_id


> Statuses, already in `internal/order/status.go`: `placed`, `accepted`, `preparing`, `ready`, `picked_up`, `delivered`, `rejected`, `cancelled`.

_Wasn`t order.created been named placed?_

Events types for `order`:
    - order.created
    - order.accepted
    - order.rejected
    - order.ready

> [!NOTE]
> Public JSON does not send `caller_id`. Gateway does!

| From | To | Protocol | Caller waits? |
|---|---|---|---|
| phone | `gateway` | HTTP | yes |
| `gateway` | `order` | gRPC | yes |
| `order` | Postgres | SQL | yes, one transaction |
| `order` | topic `orders.v1` | Kafka | no |
| `kitchen`, `notifier` | topic `orders.v1` | Kafka | they read later |
| kitchen tablet | `gateway` | HTTP | yes, for accept / reject / ready |


## Place order

_Numbered sequence from the student tap to the kitchen seeing the ticket. Mark the step that returns HTTP to the student._

1. Student `POST /v1/orders` with `Authorization` and `Idempotency-Key`.
2. Gateway checks the token (session 5) and calls `OrderService.CreateOrder` with a deadline.
3. `order` inserts `orders`, `order_items`, and an outbox row in one transaction. Status is `placed`. The price is copied from `menu_items`.
4. Gateway returns `201` and the order id. The notifier has not run. That is success.
5. A publisher reads unpublished outbox rows and produces to `orders.v1`. The message key is the order id.
6. `kitchen` and `notifier` read the event. They are separate consumer groups, so both see it.
7. Staff `POST /v1/kitchen/orders/{id}/accept`. Status becomes `accepted` only from `placed`. That command is synchronous. Another outbox row, `order.accepted`, is written in the same transaction.

Statuses, already in `internal/order/status.go`: `placed`, `accepted`, `preparing`, `ready`, `picked_up`, `delivered`, `rejected`, `cancelled`.

## SLO

__One latency SLO and one "kitchen sees the order" SLO. Each needs an endpoint or event and a number.__

- 99% of `POST /v1/orders` succeed or fail in under 300 ms. The kitchen's human is not included.
- 99% of committed orders are visible to the kitchen within 5 seconds.

## Failures

Three failures. For each: what broke, what the student sees, what is still true in Postgres, which session handles it.

1. Process dies after database commit
    - What broke: Process crashes before publishing order.created to Kafka.
    - Student sees: Order submission may time out or appear stuck.
    - Postgres: Order exists exactly once, with pending status.
    - Who handles it: Transactional Outbox publisher retries publishing the event.

2. Kafka delivers the same event twice
    - What broke: Consumer processes an event but crashes before committing its Kafka offset.
    - Student sees: Usually nothing unusual.
    - Postgres: Order still exists exactly once; duplicate processing must not create duplicate kitchen orders.
    - Who handles it: Kitchen consumer uses idempotency/deduplication.

3. Kitchen service is unavailable
    - What broke: Kitchen service or its consumer goes offline.
    - Student sees: Order submitted successfully, but kitchen confirmation is delayed.
    - Postgres: Order remains pending.
    - Who handles it: Kafka retains the event; kitchen consumer processes it after recovery.

## Non-goals

_What this course will not build._

- No Maps and GPS.
- No Real card payments
- No additional datebases or campuses
- No GraphSQL
- No "T-sourcing" the order. (In human terms state of the order is stored in database and NOT piled on in sequence of events.)


## API

| Caller | Call | Sync? |
|---|---|---|
| student           | `POST /v1/orders`                         | yes |
| student           | `GET /v1/orders/{id}`                     | yes |
| anyone            | `GET /v1/restaurants`                     | yes |
| anyone            | `GET /v1/restaurants/{id}/menu`           | yes |
| kitchen           | `POST /v1/kitchen/orders/{id}/accept`     | yes |
| kitchen           | `POST /v1/kitchen/orders/{id}/reject`     | yes |
| kitchen           | `POST /v1/kitchen/orders/{id}/ready`      | yes |
| gateway → order   | `CreateOrder`, `GetOrder`                 | yes |
| gateway → kitchen | `AcceptOrder`, `RejectOrder`, `MarkReady` | yes |

