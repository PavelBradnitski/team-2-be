package repository

import (
	"context"
	"fmt"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/internal/config"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// FileRepository определяет методы для взаимодействия с хранилищем метаданных файлов.
type FileRepository interface {
	Save(ctx context.Context, file *models.File) error
	FindByID(ctx context.Context, id uuid.UUID) (*models.File, error)
	DeleteByID(ctx context.Context, id uuid.UUID) error
}

// NewDBPool создает и возвращает новый пул соединений к базе данных.
func NewDBPool(cfg config.PostgresConfig) (*pgxpool.Pool, error) {
	connString := fmt.Sprintf("postgres://%s:%s@%s:%s/%s", cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.DBName)
	pool, err := pgxpool.New(context.Background(), connString)
	if err != nil {
		return nil, fmt.Errorf("не удалось создать пул соединений: %w", err)
	}
	return pool, nil
}
