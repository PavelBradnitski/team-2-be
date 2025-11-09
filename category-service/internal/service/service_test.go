package service

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-1-auth-definitions/roles"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/category-service/internal/dto"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/category-service/internal/models"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/category-service/internal/repository"
)

// mockCategoryRepository - это наша заглушка для слоя данных.
type mockCategoryRepository struct {
	CreateFunc   func(ctx context.Context, category *models.Category) (int64, error)
	GetAllFunc   func(ctx context.Context) ([]models.Category, error)
	GetByIDFunc  func(ctx context.Context, id int64) (*models.Category, error)
	GetByIDsFunc func(ctx context.Context, ids []int64) ([]models.Category, error)
}

// Реализуем методы интерфейса, вызывая соответствующие функции-заглушки.
func (m *mockCategoryRepository) Create(ctx context.Context, category *models.Category) (int64, error) {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, category)
	}
	panic("CreateFunc not implemented")
}
func (m *mockCategoryRepository) GetAll(ctx context.Context) ([]models.Category, error) {
	if m.GetAllFunc != nil {
		return m.GetAllFunc(ctx)
	}
	panic("GetAllFunc not implemented")
}
func (m *mockCategoryRepository) GetByID(ctx context.Context, id int64) (*models.Category, error) {
	if m.GetByIDFunc != nil {
		return m.GetByIDFunc(ctx, id)
	}
	panic("GetByIDFunc not implemented")
}
func (m *mockCategoryRepository) GetByIDs(ctx context.Context, ids []int64) ([]models.Category, error) {
	if m.GetByIDsFunc != nil {
		return m.GetByIDsFunc(ctx, ids)
	}
	panic("GetByIDsFunc not implemented")
}

func TestCreateCategory(t *testing.T) {
	ctx := context.Background()
	mockRepo := &mockCategoryRepository{}
	categoryService := NewCategoryService(mockRepo)

	input := dto.CreateCategoryInput{Name: "New Category"}

	t.Run("Success - Admin creates category", func(t *testing.T) {
		mockRepo.CreateFunc = func(ctx context.Context, category *models.Category) (int64, error) {
			assert.Equal(t, input.Name, category.Name)
			return 1, nil
		}

		id, err := categoryService.CreateCategory(ctx, input, string(roles.Admin))

		require.NoError(t, err)
		assert.Equal(t, int64(1), id)
	})

	t.Run("Success - HR creates category", func(t *testing.T) {
		mockRepo.CreateFunc = func(ctx context.Context, category *models.Category) (int64, error) {
			return 2, nil
		}

		id, err := categoryService.CreateCategory(ctx, input, string(roles.HR))

		require.NoError(t, err)
		assert.Equal(t, int64(2), id)
	})

	t.Run("Failure - Forbidden for Specialist", func(t *testing.T) {
		repoCalled := false
		mockRepo.CreateFunc = func(ctx context.Context, category *models.Category) (int64, error) {
			repoCalled = true
			return 0, nil
		}

		id, err := categoryService.CreateCategory(ctx, input, string(roles.Specialist))

		require.Error(t, err)
		assert.True(t, errors.Is(err, ErrForbidden))
		assert.Equal(t, int64(0), id)
		assert.False(t, repoCalled, "Repository should not be called when user is forbidden")
	})

	t.Run("Failure - Repository returns duplicate error", func(t *testing.T) {
		mockRepo.CreateFunc = func(ctx context.Context, category *models.Category) (int64, error) {
			return 0, repository.ErrDuplicateCategory
		}

		id, err := categoryService.CreateCategory(ctx, input, string(roles.Admin))

		require.Error(t, err)
		assert.True(t, errors.Is(err, repository.ErrDuplicateCategory))
		assert.Equal(t, int64(0), id)
	})

	t.Run("Failure - Repository returns generic error", func(t *testing.T) {
		genericErr := errors.New("database connection failed")
		mockRepo.CreateFunc = func(ctx context.Context, category *models.Category) (int64, error) {
			return 0, genericErr
		}

		id, err := categoryService.CreateCategory(ctx, input, string(roles.Admin))

		require.Error(t, err)
		assert.Contains(t, err.Error(), "service.CreateCategory")
		assert.True(t, errors.Is(err, genericErr))
		assert.Equal(t, int64(0), id)
	})
}

func TestGetCategoryByID(t *testing.T) {
	ctx := context.Background()
	mockRepo := &mockCategoryRepository{}
	categoryService := NewCategoryService(mockRepo)

	t.Run("Success - Category found", func(t *testing.T) {
		expectedCategory := &models.Category{ID: 1, Name: "Test"}
		mockRepo.GetByIDFunc = func(ctx context.Context, id int64) (*models.Category, error) {
			assert.Equal(t, int64(1), id)
			return expectedCategory, nil
		}

		category, err := categoryService.GetCategoryByID(ctx, 1)

		require.NoError(t, err)
		assert.Equal(t, expectedCategory, category)
	})

	t.Run("Failure - Category not found", func(t *testing.T) {
		mockRepo.GetByIDFunc = func(ctx context.Context, id int64) (*models.Category, error) {
			return nil, repository.ErrCategoryNotFound
		}

		category, err := categoryService.GetCategoryByID(ctx, 999)

		require.Error(t, err)
		assert.True(t, errors.Is(err, repository.ErrCategoryNotFound))
		assert.Nil(t, category)
	})
}

func TestListCategories(t *testing.T) {
	ctx := context.Background()
	mockRepo := &mockCategoryRepository{}
	categoryService := NewCategoryService(mockRepo)

	t.Run("Success - Returns list of categories", func(t *testing.T) {
		expectedCategories := []models.Category{
			{ID: 1, Name: "Category A"},
			{ID: 2, Name: "Category B"},
		}
		mockRepo.GetAllFunc = func(ctx context.Context) ([]models.Category, error) {
			return expectedCategories, nil
		}

		categories, err := categoryService.ListCategories(ctx)

		// Проверяем результат
		require.NoError(t, err)
		assert.Equal(t, expectedCategories, categories)
	})

	t.Run("Success - Returns empty list when no categories", func(t *testing.T) {
		expectedCategories := []models.Category{}
		mockRepo.GetAllFunc = func(ctx context.Context) ([]models.Category, error) {
			return expectedCategories, nil
		}

		categories, err := categoryService.ListCategories(ctx)

		require.NoError(t, err)
		assert.Len(t, categories, 0)
		assert.Equal(t, expectedCategories, categories)
	})

	t.Run("Failure - Repository returns an error", func(t *testing.T) {
		repoErr := errors.New("something went wrong")
		mockRepo.GetAllFunc = func(ctx context.Context) ([]models.Category, error) {
			return nil, repoErr
		}

		categories, err := categoryService.ListCategories(ctx)

		require.Error(t, err)
		assert.True(t, errors.Is(err, repoErr))
		assert.Nil(t, categories)
	})
}

func TestGetCategoriesByIDs(t *testing.T) {
	ctx := context.Background()
	mockRepo := &mockCategoryRepository{}
	categoryService := NewCategoryService(mockRepo)

	t.Run("Success - Returns categories for given IDs", func(t *testing.T) {
		inputIDs := []int64{1, 3}
		expectedCategories := []models.Category{
			{ID: 1, Name: "Category A"},
			{ID: 3, Name: "Category C"},
		}
		mockRepo.GetByIDsFunc = func(ctx context.Context, ids []int64) ([]models.Category, error) {
			assert.Equal(t, inputIDs, ids)
			return expectedCategories, nil
		}

		categories, err := categoryService.GetCategoriesByIDs(ctx, inputIDs)

		require.NoError(t, err)
		assert.Equal(t, expectedCategories, categories)
	})

	t.Run("Success - Returns empty list for non-existent IDs", func(t *testing.T) {
		inputIDs := []int64{99, 100}
		expectedCategories := []models.Category{}
		mockRepo.GetByIDsFunc = func(ctx context.Context, ids []int64) ([]models.Category, error) {
			assert.Equal(t, inputIDs, ids)
			return expectedCategories, nil
		}

		categories, err := categoryService.GetCategoriesByIDs(ctx, inputIDs)

		require.NoError(t, err)
		assert.Len(t, categories, 0)
	})

	t.Run("Success - Returns empty list for empty input IDs", func(t *testing.T) {
		inputIDs := []int64{}
		mockRepo.GetByIDsFunc = func(ctx context.Context, ids []int64) ([]models.Category, error) {
			return nil, nil
		}

		categories, err := categoryService.GetCategoriesByIDs(ctx, inputIDs)

		require.NoError(t, err)
		assert.Len(t, categories, 0)
	})

	t.Run("Failure - Repository returns an error", func(t *testing.T) {
		inputIDs := []int64{1, 2}
		repoErr := errors.New("something went wrong")
		mockRepo.GetByIDsFunc = func(ctx context.Context, ids []int64) ([]models.Category, error) {
			return nil, repoErr
		}

		categories, err := categoryService.GetCategoriesByIDs(ctx, inputIDs)

		require.Error(t, err)
		assert.True(t, errors.Is(err, repoErr))
		assert.Nil(t, categories)
	})
}
