package main

import (
	"fmt"
	"context"
	"time"
)

import (
	"campuseats/internal/gen/sqlc"
)

// It's hard to figure out stuff when you are dipped into boiling water.. You know what I mean?
// This:
/*\ 
	- connects to postgres db
	- creates order or fails
	- iterates all orders in Create parameters
\*/

type CreateParams struct {
    UserID         string
    RestaurantID   string
    IdempotencyKey *string
    Items          []CreateItem
}

type CreateItem struct {
    MenuItemID string
    Qty        int32
}

type Order struct {
    ID           string
    UserID       string
    RestaurantID string
    Status       string
    CreatedAt    time.Time
}

func toOrder(row sqlc.CreateOrderRow) Order {
    return Order{
        ID:           row.ID,
        UserID:       row.UserID,
        RestaurantID: row.RestaurantID,
        Status:       row.Status,
        CreatedAt:    row.CreatedAt.Time,
    }
}

func (s *Store) Create(ctx context.Context, in CreateParams) (Order, error) {
    tx, err := s.pool.Begin(ctx)
    if err != nil {
        return Order{}, err
    }
    defer tx.Rollback(ctx)

    q := s.q.WithTx(tx)
    row, err := q.CreateOrder(ctx, sqlc.CreateOrderParams{
        UserID:         in.UserID,
        RestaurantID:   in.RestaurantID,
        IdempotencyKey: in.IdempotencyKey, // *string; nil when the request has no key
    })
    if err != nil {
        return Order{}, err
    }
    for _, item := range in.Items {
        menu, err := q.GetMenuItem(ctx, item.MenuItemID)
        if err != nil {
            return Order{}, err
        }
        if menu.RestaurantID != in.RestaurantID || !menu.Available {
            return Order{}, fmt.Errorf("menu item %s is not sold here", item.MenuItemID)
        }
        if err := q.CreateOrderItem(ctx, sqlc.CreateOrderItemParams{
            OrderID:    row.ID,
            MenuItemID: item.MenuItemID,
            Qty:        item.Qty,
            PriceCents: menu.PriceCents,
        }); err != nil {
            return Order{}, err
        }
    }
    // Session 6: insert the outbox row here, before commit.
    if err := tx.Commit(ctx); err != nil {
        return Order{}, err
    }
    return toOrder(row), nil
}
