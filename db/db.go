package database

import (
	"context"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Connect() (*pgxpool.Pool, error) {
	connString := os.Getenv("DATABASE_URL")
	if connString == "" {
		connString = "postgres://postgres:admin@localhost:5432/sr_todo"
	}

	pool, err := pgxpool.New(context.Background(), connString)
	return pool, err
}
