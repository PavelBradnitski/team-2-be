package repository

import (
	"context"
	"errors"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/models"
)

// ErrDocumentNotFound возвращается, когда документ не найден в хранилище.
var ErrDocumentNotFound = errors.New("document not found")

type GetDocumentsParams struct {
	SearchTerm *string // Указатель, чтобы отличить пустую строку от отсутствия параметра
	CategoryID *int64
	VisibleTo  []string // Слайс для фильтрации по нескольким ролям
	SortBy     string   // Поле для сортировки
	SortOrder  string   // Порядок сортировки (ASC/DESC)
	Limit      int      // лимит записей для запроса
	Cursor     int64    // курсор на последнюю запись
}

// DocumentRepository определяет методы для взаимодействия с хранилищем документов.
type DocumentRepository interface {
	Create(ctx context.Context, doc *models.Document) (int64, error)
	GetWithFilters(ctx context.Context, params GetDocumentsParams) ([]models.Document, error)
	GetByID(ctx context.Context, id int64) (*models.Document, error)
	Update(ctx context.Context, doc *models.Document) error
	Delete(ctx context.Context, id int64) error
}
