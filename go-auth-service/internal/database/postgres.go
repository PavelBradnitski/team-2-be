package database

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/go-auth-service/internal/config"
)

// NewConnection создает и возвращает пул соединений с PostgreSQL
func NewConnection(cfg config.PostgresConfig) (*pgxpool.Pool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	dbpool, err := pgxpool.New(ctx, cfg.DSN())
	if err != nil {
		return nil, err
	}

	// Проверяем, что соединение действительно работает
	if err = dbpool.Ping(ctx); err != nil {
		return nil, err
	}

	log.Println("Успешное подключение к PostgreSQL")
	return dbpool, nil
}
