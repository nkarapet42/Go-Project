package db

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"log"
)

type Postgres struct {
	Pool *pgxpool.Pool
}

func NewPostgres(cfg map[string]string) (*Postgres, error) {
	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		cfg["user"],
		cfg["password"],
		cfg["host"],
		cfg["port"],
		cfg["dbname"],
		cfg["sslmode"],
	)

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		return nil, err
	}

	err = pool.Ping(context.Background())
	if err != nil {
		return nil, err
	}

	log.Println("Connected to PostgreSQL")

	return &Postgres{Pool: pool}, nil
}
