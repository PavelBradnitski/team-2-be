package repository

import (
	"context"
	"errors"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/category-service/internal/models"
)

var ErrCategoryNotFound = errors.New("category not found")
var ErrDuplicateCategory = errors.New("category with this name already exists")

type CategoryRepository interface {
	Create(ctx context.Context, category *models.Category) (int64, error)
	GetAll(ctx context.Context) ([]models.Category, error)
	GetByID(ctx context.Context, id int64) (*models.Category, error)
	GetByIDs(ctx context.Context, ids []int64) ([]models.Category, error)
}
