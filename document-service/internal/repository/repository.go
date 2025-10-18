package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/config"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/models"
)

// ErrDocumentNotFound возвращается, когда документ не найден в хранилище.
var ErrDocumentNotFound = errors.New("document not found")

type GetDocumentsParams struct {
	SearchTerm *string  // Указатель, чтобы отличить пустую строку от отсутствия параметра
	VisibleTo  []string // Слайс для фильтрации по нескольким ролям
	SortBy     string   // Поле для сортировки
	SortOrder  string   // Порядок сортировки (ASC/DESC)
}

// DocumentRepository определяет методы для взаимодействия с хранилищем документов.
type DocumentRepository interface {
	Create(ctx context.Context, doc *models.Document) (int64, error)
	GetWithFilters(ctx context.Context, params GetDocumentsParams) ([]models.Document, error)
	GetByID(ctx context.Context, id int64) (*models.Document, error)
	Update(ctx context.Context, doc *models.Document) error
	Delete(ctx context.Context, id int64) error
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
