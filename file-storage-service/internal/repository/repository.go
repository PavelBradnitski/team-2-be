package repository

import (
	"context"

	"github.com/PavelBradnitski/team-2-be/file-storage-service/internal/models"

	"github.com/google/uuid"
)

// FileRepository определяет методы для взаимодействия с хранилищем метаданных файлов.
type FileRepository interface {
	Save(ctx context.Context, file *models.File) error
	FindByID(ctx context.Context, id uuid.UUID) (*models.File, error)
	DeleteByID(ctx context.Context, id uuid.UUID) error
}
