package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/handler"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/models"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/repository"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/service"
)

// mockUserService - это "мок" для UserService
type mockUserService struct {
	CreateUserFunc              func(ctx context.Context, args service.CreateUserArgs) (*models.User, error)
	ListUsersFunc               func(ctx context.Context, filter repository.UserFilter) (*service.ListUsersResult, error)
	GetUserByIDFunc             func(ctx context.Context, userID int64) (*models.User, error)
	UpdateUserRoleFunc          func(ctx context.Context, userID int64, newRole string) (*models.User, error)
	FindProfileIDsByUserIDsFunc func(ctx context.Context, userIDs []int64) (map[int64]int64, error)
}

// Реализуем интерфейсы, который ожидает хендлер
func (m *mockUserService) CreateUser(ctx context.Context, args service.CreateUserArgs) (*models.User, error) {
	return m.CreateUserFunc(ctx, args)
}
func (m *mockUserService) ListUsers(ctx context.Context, filter repository.UserFilter) (*service.ListUsersResult, error) {
	return m.ListUsersFunc(ctx, filter)
}
func (m *mockUserService) GetUserByID(ctx context.Context, userID int64) (*models.User, error) {
	return m.GetUserByIDFunc(ctx, userID)
}
func (m *mockUserService) UpdateUserRole(ctx context.Context, userID int64, newRole string) (*models.User, error) {
	return m.UpdateUserRoleFunc(ctx, userID, newRole)
}

func (m *mockUserService) GetProfileIDsForUsers(ctx context.Context, userIDs []int64) (map[int64]int64, error) {
	return m.FindProfileIDsByUserIDsFunc(ctx, userIDs)
}

// setupTestRouter создает тестовый Gin-роутер с нашим хендлером
func setupTestRouter(mockService *mockUserService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.Default()

	discardLogger := slog.New(slog.NewTextHandler(io.Discard, nil))

	userHandler := handler.NewUserHandler(discardLogger, mockService)

	userRoutes := router.Group("/users")
	{
		userRoutes.POST("", userHandler.CreateUser)
		userRoutes.GET("", userHandler.ListUsers)
		userRoutes.GET("/:id", userHandler.GetUserByID)
		userRoutes.PUT("/:id/role", userHandler.UpdateUserRole)
	}

	return router
}

func TestUserHandler_CreateUser(t *testing.T) {
	testCases := []struct {
		name                 string
		requestBody          string
		setupMock            func(*mockUserService)
		expectedStatus       int
		expectedBodyContains string
	}{
		{
			name:        "Success",
			requestBody: `{"first_name": "John", "last_name": "Doe", "email": "john.doe@example.com", "role": "admin"}`,
			setupMock: func(mock *mockUserService) {
				mock.CreateUserFunc = func(ctx context.Context, args service.CreateUserArgs) (*models.User, error) {
					assert.Equal(t, "John", args.FirstName)
					return &models.User{
						ID:        1,
						Email:     "john.doe@example.com",
						Role:      "admin",
						Status:    models.StatusPendingConfirmation,
						CreatedAt: time.Now(),
					}, nil
				}
			},
			expectedStatus:       http.StatusCreated,
			expectedBodyContains: `"id":1`,
		},
		{
			name:                 "Invalid JSON",
			requestBody:          `{"first_name": "John", ...}`, // Невалидный JSON
			setupMock:            func(mock *mockUserService) {},
			expectedStatus:       http.StatusBadRequest,
			expectedBodyContains: "Некорректные входные данные",
		},
		{
			name:        "Email Exists",
			requestBody: `{"first_name": "John", "last_name": "Doe", "email": "john.doe@example.com", "role": "admin"}`,
			setupMock: func(mock *mockUserService) {
				mock.CreateUserFunc = func(ctx context.Context, args service.CreateUserArgs) (*models.User, error) {
					return nil, service.ErrEmailExists
				}
			},
			expectedStatus:       http.StatusConflict,
			expectedBodyContains: service.ErrEmailExists.Error(),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			mockService := &mockUserService{}
			tc.setupMock(mockService)
			router := setupTestRouter(mockService)

			recorder := httptest.NewRecorder()
			req, _ := http.NewRequest(http.MethodPost, "/users", bytes.NewBufferString(tc.requestBody))
			req.Header.Set("Content-Type", "application/json")

			// Act
			router.ServeHTTP(recorder, req)

			// Assert
			assert.Equal(t, tc.expectedStatus, recorder.Code)
			assert.Contains(t, recorder.Body.String(), tc.expectedBodyContains)
		})
	}
}

// =============================================================================
// ТЕСТ ДЛЯ GET /users
// =============================================================================
func TestUserHandler_ListUsers(t *testing.T) {
	testCases := []struct {
		name                 string
		queryParams          string
		setupMock            func(*mockUserService)
		expectedStatus       int
		expectedBodyContains string
		checkJSON            func(*testing.T, []byte)
	}{
		{
			name:        "Success - first page",
			queryParams: "?limit=2",
			setupMock: func(mock *mockUserService) {
				mock.ListUsersFunc = func(ctx context.Context, filter repository.UserFilter) (*service.ListUsersResult, error) {
					assert.Equal(t, 2, filter.Limit)
					assert.Equal(t, int64(0), filter.Cursor) // Курсор по умолчанию
					return &service.ListUsersResult{
						Users: []models.User{
							{ID: 1, Email: "user1@test.com"},
							{ID: 2, Email: "user2@test.com"},
						},
						NextCursor: 2,
						HasMore:    true,
					}, nil
				}
			},
			expectedStatus: http.StatusOK,
			checkJSON: func(t *testing.T, body []byte) {
				var resp handler.ListUsersResponse
				err := json.Unmarshal(body, &resp)
				require.NoError(t, err)
				assert.Len(t, resp.Data, 2)
				assert.True(t, resp.HasMore)
				assert.Equal(t, int64(2), resp.NextCursor)
				assert.Equal(t, "user1@test.com", resp.Data[0].Email)
			},
		},
		{
			name:        "Success - with cursor",
			queryParams: "?limit=2&cursor=2",
			setupMock: func(mock *mockUserService) {
				mock.ListUsersFunc = func(ctx context.Context, filter repository.UserFilter) (*service.ListUsersResult, error) {
					assert.Equal(t, 2, filter.Limit)
					assert.Equal(t, int64(2), filter.Cursor)
					return &service.ListUsersResult{
						Users:      []models.User{},
						NextCursor: 0,
						HasMore:    false,
					}, nil
				}
			},
			expectedStatus: http.StatusOK,
			checkJSON: func(t *testing.T, body []byte) {
				var resp handler.ListUsersResponse
				err := json.Unmarshal(body, &resp)
				require.NoError(t, err)
				assert.Len(t, resp.Data, 0)
				assert.False(t, resp.HasMore)
			},
		},
		{
			name:                 "Invalid limit",
			queryParams:          "?limit=abc",
			setupMock:            func(mock *mockUserService) {},
			expectedStatus:       http.StatusBadRequest,
			expectedBodyContains: "Некорректный параметр limit",
		},
		{
			name:        "Service error",
			queryParams: "",
			setupMock: func(mock *mockUserService) {
				mock.ListUsersFunc = func(ctx context.Context, filter repository.UserFilter) (*service.ListUsersResult, error) {
					return nil, errors.New("database error")
				}
			},
			expectedStatus:       http.StatusInternalServerError,
			expectedBodyContains: "Внутренняя ошибка сервера",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			mockService := &mockUserService{}
			tc.setupMock(mockService)
			router := setupTestRouter(mockService)

			recorder := httptest.NewRecorder()
			req, _ := http.NewRequest(http.MethodGet, "/users"+tc.queryParams, nil)

			// Act
			router.ServeHTTP(recorder, req)

			// Assert
			assert.Equal(t, tc.expectedStatus, recorder.Code)
			if tc.expectedBodyContains != "" {
				assert.Contains(t, recorder.Body.String(), tc.expectedBodyContains)
			}
			if tc.checkJSON != nil {
				tc.checkJSON(t, recorder.Body.Bytes())
			}
		})
	}
}

// =============================================================================
// ТЕСТ ДЛЯ GET /users/:id
// =============================================================================
func TestUserHandler_GetUserByID(t *testing.T) {
	testCases := []struct {
		name                 string
		userID               string
		setupMock            func(*mockUserService)
		expectedStatus       int
		expectedBodyContains string
	}{
		{
			name:   "Success",
			userID: "1",
			setupMock: func(mock *mockUserService) {
				mock.GetUserByIDFunc = func(ctx context.Context, userID int64) (*models.User, error) {
					require.Equal(t, int64(1), userID)
					return &models.User{
						ID:        1,
						FirstName: "John",
						LastName:  "Doe",
						Email:     "john.doe@example.com",
					}, nil
				}
			},
			expectedStatus:       http.StatusOK,
			expectedBodyContains: `"first_name":"John"`,
		},
		{
			name:   "Not Found",
			userID: "999",
			setupMock: func(mock *mockUserService) {
				mock.GetUserByIDFunc = func(ctx context.Context, userID int64) (*models.User, error) {
					return nil, repository.ErrNotFound
				}
			},
			expectedStatus:       http.StatusNotFound,
			expectedBodyContains: "пользователь не найден",
		},
		{
			name:                 "Invalid ID",
			userID:               "abc",
			setupMock:            func(mock *mockUserService) {},
			expectedStatus:       http.StatusBadRequest,
			expectedBodyContains: "некорректный ID",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			mockService := &mockUserService{}
			tc.setupMock(mockService)
			router := setupTestRouter(mockService)

			recorder := httptest.NewRecorder()
			req, _ := http.NewRequest(http.MethodGet, "/users/"+tc.userID, nil)

			// Act
			router.ServeHTTP(recorder, req)

			// Assert
			assert.Equal(t, tc.expectedStatus, recorder.Code)
			assert.Contains(t, recorder.Body.String(), tc.expectedBodyContains)
		})
	}
}

// =============================================================================
// ТЕСТ ДЛЯ PUT /users/:id/role
// =============================================================================
func TestUserHandler_UpdateUserRole(t *testing.T) {
	testCases := []struct {
		name                 string
		userID               string
		requestBody          string
		setupMock            func(*mockUserService)
		expectedStatus       int
		expectedBodyContains string
	}{
		{
			name:        "Success",
			userID:      "1",
			requestBody: `{"role": "manager"}`,
			setupMock: func(mock *mockUserService) {
				mock.UpdateUserRoleFunc = func(ctx context.Context, userID int64, newRole string) (*models.User, error) {
					assert.Equal(t, int64(1), userID)
					assert.Equal(t, "manager", newRole)
					return &models.User{ID: 1, Role: "manager"}, nil
				}
			},
			expectedStatus:       http.StatusOK,
			expectedBodyContains: `"role":"manager"`,
		},
		{
			name:        "User Not Found",
			userID:      "999",
			requestBody: `{"role": "manager"}`,
			setupMock: func(mock *mockUserService) {
				mock.UpdateUserRoleFunc = func(ctx context.Context, userID int64, newRole string) (*models.User, error) {
					return nil, repository.ErrNotFound
				}
			},
			expectedStatus:       http.StatusNotFound,
			expectedBodyContains: "Пользователь не найден",
		},
		{
			name:                 "Invalid User ID",
			userID:               "abc",
			requestBody:          `{"role": "manager"}`,
			setupMock:            func(mock *mockUserService) {},
			expectedStatus:       http.StatusBadRequest,
			expectedBodyContains: "Некорректный ID",
		},
		{
			name:        "Invalid Role in Request",
			userID:      "1",
			requestBody: `{"role": "invalid_role"}`,
			setupMock: func(mock *mockUserService) {
				mock.UpdateUserRoleFunc = func(ctx context.Context, userID int64, newRole string) (*models.User, error) {
					return nil, service.ErrRoleNotSupported
				}
			},
			expectedStatus:       http.StatusBadRequest,
			expectedBodyContains: service.ErrRoleNotSupported.Error(),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			mockService := &mockUserService{}
			tc.setupMock(mockService)
			router := setupTestRouter(mockService)

			recorder := httptest.NewRecorder()
			req, _ := http.NewRequest(http.MethodPut, "/users/"+tc.userID+"/role", bytes.NewBufferString(tc.requestBody))
			req.Header.Set("Content-Type", "application/json")

			// Act
			router.ServeHTTP(recorder, req)

			// Assert
			assert.Equal(t, tc.expectedStatus, recorder.Code)
			assert.Contains(t, recorder.Body.String(), tc.expectedBodyContains)
		})
	}
}
