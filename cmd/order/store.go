package main

import (
    "github.com/jackc/pgx/v5/pgxpool"
    "campuseats/internal/gen/sqlc"
)

type Store struct {
    pool *pgxpool.Pool
    q    *sqlc.Queries
}

func NewStore(pool *pgxpool.Pool) *Store {
    return &Store{
        pool: pool,
        q:    sqlc.New(pool),
    }
}
