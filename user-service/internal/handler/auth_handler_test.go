package handler_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/handler"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/repository"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/service"
)

// mockAuthService - это "мок" для AuthService.
type mockAuthService struct {
	SetPasswordFunc              func(ctx context.Context, token, password string) error
	LoginFunc                    func(ctx context.Context, email, password string) (string, string, error)
	GenerateSetPasswordTokenFunc func(userID int64) (string, error)
	ValidateAccessTokenFunc      func(tokenString string) (*service.AuthClaims, error)
	RefreshAccessTokenFunc       func(ctx context.Context, refreshToken string) (string, string, error)
	LogoutFunc                   func(ctx context.Context, refreshToken string) error
}

// Убедимся, что наш мок удовлетворяет новому интерфейсу.
var _ service.AuthServiceProvider = (*mockAuthService)(nil)

func (m *mockAuthService) SetPassword(ctx context.Context, token, password string) error {
	return m.SetPasswordFunc(ctx, token, password)
}
func (m *mockAuthService) Login(ctx context.Context, email, password string) (string, string, error) {
	return m.LoginFunc(ctx, email, password)
}
func (m *mockAuthService) GenerateSetPasswordToken(userID int64) (string, error) {
	return m.GenerateSetPasswordTokenFunc(userID)
}
func (m *mockAuthService) ValidateAccessToken(tokenString string) (*service.AuthClaims, error) {
	return m.ValidateAccessTokenFunc(tokenString)
}
func (m *mockAuthService) RefreshAccessToken(ctx context.Context, refreshToken string) (string, string, error) {
	return m.RefreshAccessTokenFunc(ctx, refreshToken)
}
func (m *mockAuthService) Logout(ctx context.Context, refreshToken string) error {
	return m.LogoutFunc(ctx, refreshToken)
}

// setupAuthTestRouter создает тестовый Gin-роутер с AuthHandler.
func setupAuthTestRouter(mockService service.AuthServiceProvider) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.Default()

	discardLogger := slog.New(slog.NewTextHandler(io.Discard, nil))

	authHandler := handler.NewAuthHandler(discardLogger, mockService)

	authRoutes := router.Group("/auth")
	{
		authRoutes.POST("/set-password", authHandler.SetPassword)
		authRoutes.POST("/login", authHandler.Login)
	}

	return router
}

func TestAuthHandler_SetPassword(t *testing.T) {
	testCases := []struct {
		name                 string
		requestBody          string
		setupMock            func(*mockAuthService)
		expectedStatus       int
		expectedBodyContains string
	}{
		{
			name:        "Success",
			requestBody: `{"token": "valid_token", "password": "StrongPassword123"}`,
			setupMock: func(mock *mockAuthService) {
				mock.SetPasswordFunc = func(ctx context.Context, token, password string) error {
					assert.Equal(t, "valid_token", token)
					assert.Equal(t, "StrongPassword123", password)
					return nil
				}
			},
			expectedStatus:       http.StatusOK,
			expectedBodyContains: "Ваш аккаунт успешно подтвержден",
		},
		{
			name:        "Invalid Token",
			requestBody: `{"token": "invalid_token", "password": "password"}`,
			setupMock: func(mock *mockAuthService) {
				mock.SetPasswordFunc = func(ctx context.Context, token, password string) error {
					return service.ErrInvalidToken
				}
			},
			expectedStatus:       http.StatusUnauthorized,
			expectedBodyContains: service.ErrInvalidToken.Error(),
		},
		{
			name:        "Weak Password",
			requestBody: `{"token": "valid_token", "password": "weak"}`,
			setupMock: func(mock *mockAuthService) {
				mock.SetPasswordFunc = func(ctx context.Context, token, password string) error {
					return service.ErrWeakPassword
				}
			},
			expectedStatus:       http.StatusBadRequest,
			expectedBodyContains: service.ErrWeakPassword.Error(),
		},
		{
			name:        "User Not Found",
			requestBody: `{"token": "valid_token", "password": "password"}`,
			setupMock: func(mock *mockAuthService) {
				mock.SetPasswordFunc = func(ctx context.Context, token, password string) error {
					return repository.ErrNotFound
				}
			},
			expectedStatus:       http.StatusNotFound,
			expectedBodyContains: "Пользователь не найден",
		},
		{
			name:        "Already Confirmed",
			requestBody: `{"token": "valid_token", "password": "password"}`,
			setupMock: func(mock *mockAuthService) {
				mock.SetPasswordFunc = func(ctx context.Context, token, password string) error {
					return service.ErrUserAlreadyConfirmed
				}
			},
			expectedStatus:       http.StatusConflict,
			expectedBodyContains: service.ErrUserAlreadyConfirmed.Error(),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			mockService := &mockAuthService{}
			tc.setupMock(mockService)
			router := setupAuthTestRouter(mockService)

			recorder := httptest.NewRecorder()
			req, _ := http.NewRequest(http.MethodPost, "/auth/set-password", bytes.NewBufferString(tc.requestBody))
			req.Header.Set("Content-Type", "application/json")

			// Act
			router.ServeHTTP(recorder, req)

			// Assert
			assert.Equal(t, tc.expectedStatus, recorder.Code)
			assert.Contains(t, recorder.Body.String(), tc.expectedBodyContains)
		})
	}
}

func TestAuthHandler_Login(t *testing.T) {
	testCases := []struct {
		name                 string
		requestBody          string
		setupMock            func(*mockAuthService)
		expectedStatus       int
		expectedBodyContains string
	}{
		{
			name:        "Success",
			requestBody: `{"email": "test@example.com", "password": "password123"}`,
			setupMock: func(mock *mockAuthService) {
				mock.LoginFunc = func(ctx context.Context, email, password string) (string, string, error) {
					return "fake-jwt-token", "fake-refresh-token", nil
				}
			},
			expectedStatus:       http.StatusOK,
			expectedBodyContains: `"accessToken":"fake-jwt-token"`,
		},
		{
			name:        "Invalid Credentials",
			requestBody: `{"email": "test@example.com", "password": "wrongpassword"}`,
			setupMock: func(mock *mockAuthService) {
				mock.LoginFunc = func(ctx context.Context, email, password string) (string, string, error) {
					return "", "", service.ErrInvalidCredentials
				}
			},
			expectedStatus:       http.StatusUnauthorized,
			expectedBodyContains: service.ErrInvalidCredentials.Error(),
		},
		{
			name:        "Account Not Confirmed",
			requestBody: `{"email": "test@example.com", "password": "password123"}`,
			setupMock: func(mock *mockAuthService) {
				mock.LoginFunc = func(ctx context.Context, email, password string) (string, string, error) {
					return "", "", service.ErrAccountNotConfirmed
				}
			},
			expectedStatus:       http.StatusForbidden,
			expectedBodyContains: service.ErrAccountNotConfirmed.Error(),
		},
		{
			name:        "Internal Server Error",
			requestBody: `{"email": "test@example.com", "password": "password123"}`,
			setupMock: func(mock *mockAuthService) {
				mock.LoginFunc = func(ctx context.Context, email, password string) (string, string, error) {
					return "", "", errors.New("unexpected database error")
				}
			},
			expectedStatus:       http.StatusInternalServerError,
			expectedBodyContains: "Внутренняя ошибка сервера",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange
			mockService := &mockAuthService{}
			tc.setupMock(mockService)
			router := setupAuthTestRouter(mockService)

			recorder := httptest.NewRecorder()
			req, _ := http.NewRequest(http.MethodPost, "/auth/login", bytes.NewBufferString(tc.requestBody))
			req.Header.Set("Content-Type", "application/json")

			// Act
			router.ServeHTTP(recorder, req)

			// Assert
			assert.Equal(t, tc.expectedStatus, recorder.Code)
			assert.Contains(t, recorder.Body.String(), tc.expectedBodyContains)
			if tc.name == "Success" {
				assert.Contains(t, recorder.Body.String(), `"refreshToken":"fake-refresh-token"`)
			}
		})
	}
}
