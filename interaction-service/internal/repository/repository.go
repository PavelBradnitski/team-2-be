package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/interaction-service/internal/config"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/interaction-service/internal/models"
)

// InteractionRepository определяет методы для взаимодействия с хранилищем данных.
type InteractionRepository interface {
	AddLike(ctx context.Context, documentID, userID int64) (bool, error)
	RemoveLike(ctx context.Context, documentID, userID int64) error
	AddComment(ctx context.Context, comment models.Comment) (int64, error)
	DeleteComment(ctx context.Context, commentID, userID int64) error
	AddReadStatus(ctx context.Context, documentID, userID int64) error
	GetInteractionCounts(ctx context.Context, documentIDs []int64) (map[int64]models.InteractionCounts, error)
	GetCommentsByDocumentID(ctx context.Context, documentID int64, limit, offset int) ([]models.Comment, error)
	GetReadByUsers(ctx context.Context, documentID int64, limit, offset int) ([]models.ReadStatus, error)
	GetInteractionData(ctx context.Context, documentIDs []int64, currentUserID int64) (map[int64]models.InteractionData, error)
}

// NewDBPool создает и возвращает новый пул соединений к базе данных.
func NewDBPool(cfg config.PostgresConfig) (*pgxpool.Pool, error) {
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.DBName)

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		return nil, fmt.Errorf("unable to create connection pool: %w", err)
	}
	return pool, nil
}
