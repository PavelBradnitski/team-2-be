package handler

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
 
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert" 
	"github.com/stretchr/testify/require"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/category-service/pkg/config"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/category-service/internal/dto" 
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/category-service/internal/models"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/category-service/internal/repository"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/category-service/internal/service"
)

type mockCategoryService struct {
	CreateCategoryFunc     func(ctx context.Context, input dto.CreateCategoryInput, userRole string) (int64, error)
	ListCategoriesFunc     func(ctx context.Context) ([]models.Category, error)
	GetCategoryByIDFunc    func(ctx context.Context, id int64) (*models.Category, error)
	GetCategoriesByIDsFunc func(ctx context.Context, ids []int64) ([]models.Category, error)
}
func (m *mockCategoryService) CreateCategory(ctx context.Context, input dto.CreateCategoryInput, userRole string) (int64, error) { return m.CreateCategoryFunc(ctx, input, userRole) }
func (m *mockCategoryService) ListCategories(ctx context.Context) ([]models.Category, error) { return m.ListCategoriesFunc(ctx) }
func (m *mockCategoryService) GetCategoryByID(ctx context.Context, id int64) (*models.Category, error) { return m.GetCategoryByIDFunc(ctx, id) }
func (m *mockCategoryService) GetCategoriesByIDs(ctx context.Context, ids []int64) ([]models.Category, error) { return m.GetCategoriesByIDsFunc(ctx, ids) }


func setupTestHandler(mockService service.ICategoryService) *Handler {
	return NewHandler(HandlerParams{
		Service: mockService,
		Log:     slog.New(slog.NewTextHandler(io.Discard, nil)),
		Config:  &config.Config{JWTSecret: "test-secret"},
	})
}

func TestCreateCategory(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const (
		adminRole = "admin"
		userRole  = "specialist"
	)

	mockService := &mockCategoryService{}
	handler := setupTestHandler(mockService)

	t.Run("Success - 201 Created", func(t *testing.T) {
		mockService.CreateCategoryFunc = func(ctx context.Context, input dto.CreateCategoryInput, userRole string) (int64, error) {
			assert.Equal(t, "New Category", input.Name)
			assert.Equal(t, adminRole, userRole)
			return 1, nil
		}

		body := `{"name": "New Category"}`
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/categories", strings.NewReader(body))
		
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Set("userRole", adminRole) 

		handler.createCategory(c)

		assert.Equal(t, http.StatusCreated, w.Code)
		
		var resp dto.CreateResponse
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err) 
		assert.Equal(t, int64(1), resp.ID)
	})

	t.Run("Failure - 403 Forbidden", func(t *testing.T) {
		mockService.CreateCategoryFunc = func(ctx context.Context, input dto.CreateCategoryInput, userRole string) (int64, error) {
			if !strings.EqualFold(userRole, adminRole) {
				return 0, service.ErrForbidden
			}
			return 0, nil
		}

		body := `{"name": "Attempt"}`
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/categories", strings.NewReader(body))

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Set("userRole", userRole) 

		handler.createCategory(c)

		assert.Equal(t, http.StatusForbidden, w.Code)
	})

	t.Run("Failure - 409 Conflict on duplicate", func(t *testing.T) {
		mockService.CreateCategoryFunc = func(ctx context.Context, input dto.CreateCategoryInput, userRole string) (int64, error) {
			return 0, repository.ErrDuplicateCategory
		}

		body := `{"name": "Duplicate"}`
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/categories", strings.NewReader(body))

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Set("userRole", adminRole)

		handler.createCategory(c)

		assert.Equal(t, http.StatusConflict, w.Code)
	})
}

func TestGetCategoryByID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockService := &mockCategoryService{}
	handler := setupTestHandler(mockService)

	t.Run("Success - 200 OK", func(t *testing.T) {
		mockService.GetCategoryByIDFunc = func(ctx context.Context, id int64) (*models.Category, error) {
			require.Equal(t, int64(1), id)
			return &models.Category{ID: 1, Name: "Found"}, nil
		}

		req, _ := http.NewRequest(http.MethodGet, "/api/v1/categories/1", nil)
		
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Params = gin.Params{gin.Param{Key: "id", Value: "1"}} 

		handler.getCategoryByID(c)

		assert.Equal(t, http.StatusOK, w.Code)
		
		var resp models.Category
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, "Found", resp.Name)
	})

	t.Run("Failure - 404 Not Found", func(t *testing.T) {
		mockService.GetCategoryByIDFunc = func(ctx context.Context, id int64) (*models.Category, error) {
			return nil, repository.ErrCategoryNotFound
		}

		req, _ := http.NewRequest(http.MethodGet, "/api/v1/categories/999", nil)
		
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Params = gin.Params{gin.Param{Key: "id", Value: "999"}} 

		handler.getCategoryByID(c)

		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}