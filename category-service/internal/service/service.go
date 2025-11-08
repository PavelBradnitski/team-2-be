package service

import (
	"context"
	"errors"
	"fmt"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-1-auth-definitions/roles"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/category-service/internal/dto"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/category-service/internal/models"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/category-service/internal/repository"
)

var ErrForbidden = errors.New("access denied")

// ICategoryService определяет контракт для сервиса категорий.
type ICategoryService interface {
	CreateCategory(ctx context.Context, input dto.CreateCategoryInput, userRole string) (int64, error)
	ListCategories(ctx context.Context) ([]models.Category, error)
	GetCategoryByID(ctx context.Context, id int64) (*models.Category, error)
	GetCategoriesByIDs(ctx context.Context, ids []int64) ([]models.Category, error)
}

type CategoryService struct {
	repo repository.CategoryRepository
}

func NewCategoryService(repo repository.CategoryRepository) *CategoryService {
	return &CategoryService{repo: repo}
}

func (s *CategoryService) CreateCategory(ctx context.Context, input dto.CreateCategoryInput, userRole string) (int64, error) {
	if userRole != string(roles.Admin) && userRole != string(roles.HR) {
		return 0, ErrForbidden
	}

	category := &models.Category{
		Name: input.Name,
	}
	id, err := s.repo.Create(ctx, category)
	if err != nil {
		if errors.Is(err, repository.ErrDuplicateCategory) {
			return 0, err
		}
		return 0, fmt.Errorf("service.CreateCategory: %w", err)
	}

	return id, nil
}

func (s *CategoryService) ListCategories(ctx context.Context) ([]models.Category, error) {
	return s.repo.GetAll(ctx)
}

func (s *CategoryService) GetCategoryByID(ctx context.Context, id int64) (*models.Category, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *CategoryService) GetCategoriesByIDs(ctx context.Context, ids []int64) ([]models.Category, error) {
	return s.repo.GetByIDs(ctx, ids)
}
