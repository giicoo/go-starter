package postgres

import (
	"context"
	"log"

	"github.com/giicoo/go-starter/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

func InitDatabese(config config.Config) *pgxpool.Pool {
	pool, err := pgxpool.New(context.Background(), config.DatabaseUrl())
	if err != nil {
		log.Fatalf("postgres dont connect: %s", err.Error())
	}
	return pool
}
