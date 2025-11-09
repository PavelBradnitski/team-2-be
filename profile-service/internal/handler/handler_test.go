package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/internal/dto"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/internal/repository"
)

// mockProfileService - это наша поддельная реализация сервиса для тестов.
type mockProfileService struct {
	CreateProfileFunc         func(ctx context.Context, req dto.CreateProfileRequest) (int64, error)
	GetProfileFunc            func(ctx context.Context, userID int64) (*dto.ProfileResponse, error)
	UpdateProfileFunc         func(ctx context.Context, userID int64, req dto.UpdateProfileRequest) (*dto.ProfileResponse, error)
	UploadPhotoFunc           func(ctx context.Context, userID int64, file multipart.File, header *multipart.FileHeader) (string, error)
	DeletePhotoFunc           func(ctx context.Context, userID int64) error
	GetProfilesFunc           func(ctx context.Context, ids []int64) (map[string]dto.ProfileResponse, error)
	SearchByNamesFunc         func(ctx context.Context, query string) ([]int64, error)
	SearchProfilesFunc        func(ctx context.Context, query string) ([]int64, error)
	DeleteProfileByIDFunc     func(ctx context.Context, profileID int64) error
	DeleteProfileByUserIDFunc func(ctx context.Context, userID int64) error
}

// Реализуем методы интерфейса, который неявно определен использованием в Handler
func (m *mockProfileService) CreateProfile(ctx context.Context, req dto.CreateProfileRequest) (int64, error) {
	return m.CreateProfileFunc(ctx, req)
}
func (m *mockProfileService) GetProfile(ctx context.Context, userID int64) (*dto.ProfileResponse, error) {
	return m.GetProfileFunc(ctx, userID)
}
func (m *mockProfileService) UpdateProfile(ctx context.Context, userID int64, req dto.UpdateProfileRequest) (*dto.ProfileResponse, error) {
	return m.UpdateProfileFunc(ctx, userID, req)
}
func (m *mockProfileService) UploadPhoto(ctx context.Context, userID int64, file multipart.File, header *multipart.FileHeader) (string, error) {
	return m.UploadPhotoFunc(ctx, userID, file, header)
}
func (m *mockProfileService) DeletePhoto(ctx context.Context, userID int64) error {
	return m.DeletePhotoFunc(ctx, userID)
}
func (m *mockProfileService) GetProfiles(ctx context.Context, ids []int64) (map[string]dto.ProfileResponse, error) {
	return m.GetProfilesFunc(ctx, ids)
}
func (m *mockProfileService) SearchProfiles(ctx context.Context, query string) ([]int64, error) {
	return m.SearchByNamesFunc(ctx, query)
}

func (m *mockProfileService) DeleteProfileByID(ctx context.Context, profileID int64) error {
	return m.DeleteProfileByIDFunc(ctx, profileID)
}

func (m *mockProfileService) DeleteProfileByUserID(ctx context.Context, userID int64) error {
	return m.DeleteProfileByUserIDFunc(ctx, userID)
}

// authMiddlewareMock - это поддельная middleware, которая имитирует успешную аутентификацию,
// добавляя userID в контекст. Это нужно, чтобы наши хендлеры работали.
func authMiddlewareMock(c *gin.Context) {
	userID, _ := strconv.ParseInt(c.Param("userId"), 10, 64)
	if userID == 0 {
		userID = 1
	}
	c.Set("userID", userID)
	c.Next()
}

func TestGetProfile(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		// Arrange
		expectedProfile := &dto.ProfileResponse{FirstName: "John", LastName: "Doe"}
		mockService := &mockProfileService{
			GetProfileFunc: func(ctx context.Context, userID int64) (*dto.ProfileResponse, error) {
				require.Equal(t, int64(1), userID)
				return expectedProfile, nil
			},
		}

		handler := NewHandler(mockService, slog.Default(), "secret")
		router := gin.New()
		router.GET("/api/v1/profile/:userId", authMiddlewareMock, handler.getProfile)

		// Act
		rr := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/api/v1/profile/1", nil)
		router.ServeHTTP(rr, req)

		// Assert
		assert.Equal(t, http.StatusOK, rr.Code)

		var actualProfile dto.ProfileResponse
		err := json.Unmarshal(rr.Body.Bytes(), &actualProfile)
		require.NoError(t, err)
		assert.Equal(t, *expectedProfile, actualProfile)
	})

	t.Run("Not Found", func(t *testing.T) {
		// Arrange
		mockService := &mockProfileService{
			GetProfileFunc: func(ctx context.Context, userID int64) (*dto.ProfileResponse, error) {
				return nil, repository.ErrProfileNotFound
			},
		}
		handler := NewHandler(mockService, slog.Default(), "secret")
		router := gin.New()
		router.GET("/api/v1/profile/:userId", authMiddlewareMock, handler.getProfile)

		// Act
		rr := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/api/v1/profile/2", nil)
		router.ServeHTTP(rr, req)

		// Assert
		assert.Equal(t, http.StatusNotFound, rr.Code)
		assert.JSONEq(t, `{"error":"profile not found"}`, rr.Body.String())
	})
	t.Run("Internal Server Error", func(t *testing.T) {
		// Arrange
		mockService := &mockProfileService{
			GetProfileFunc: func(ctx context.Context, userID int64) (*dto.ProfileResponse, error) {
				return nil, errors.New("unexpected database error")
			},
		}
		handler := NewHandler(mockService, slog.Default(), "secret")
		router := gin.New()
		router.GET("/api/v1/profile/:userId", authMiddlewareMock, handler.getProfile)

		// Act
		rr := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/api/v1/profile/1", nil)
		router.ServeHTTP(rr, req)

		// Assert
		assert.Equal(t, http.StatusInternalServerError, rr.Code)
		assert.JSONEq(t, `{"error":"failed to load profile"}`, rr.Body.String())
	})
}

func TestUpdateProfile(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		// Arrange
		updateReq := dto.UpdateProfileRequest{FirstName: "Jane", LastName: "Doe"}
		expectedProfile := &dto.ProfileResponse{FirstName: "Jane", LastName: "Doe"}

		mockService := &mockProfileService{
			UpdateProfileFunc: func(ctx context.Context, userID int64, req dto.UpdateProfileRequest) (*dto.ProfileResponse, error) {
				assert.Equal(t, int64(1), userID)
				assert.Equal(t, updateReq, req)
				return expectedProfile, nil
			},
		}
		handler := NewHandler(mockService, slog.Default(), "secret")
		router := gin.New()
		router.PUT("/api/v1/profile/:userId", authMiddlewareMock, handler.updateProfile)

		// Act
		body, _ := json.Marshal(updateReq)
		rr := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPut, "/api/v1/profile/1", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(rr, req)

		// Assert
		assert.Equal(t, http.StatusOK, rr.Code)
		assert.JSONEq(t, `{"firstName":"Jane","lastName":"Doe","avatar_url":null}`, rr.Body.String())
	})

	t.Run("Bad Request", func(t *testing.T) {
		// Arrange
		mockService := &mockProfileService{}
		handler := NewHandler(mockService, slog.Default(), "secret")
		router := gin.New()
		router.PUT("/api/v1/profile/:userId", authMiddlewareMock, handler.updateProfile)

		// Act
		rr := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPut, "/api/v1/profile/1", strings.NewReader(`{"firstName":"Jane"`)) // Невалидный JSON
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(rr, req)

		// Assert
		assert.Equal(t, http.StatusBadRequest, rr.Code)
		assert.JSONEq(t, `{"error":"invalid request payload"}`, rr.Body.String())
	})
}

func TestUploadPhoto(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		// Arrange
		expectedURL := "https://example.com/presigned/avatar.jpg"
		mockService := &mockProfileService{
			UploadPhotoFunc: func(ctx context.Context, userID int64, file multipart.File, header *multipart.FileHeader) (string, error) {
				assert.Equal(t, int64(1), userID)
				assert.Equal(t, "avatar.jpg", header.Filename)
				return expectedURL, nil
			},
		}
		handler := NewHandler(mockService, slog.Default(), "secret")
		router := gin.New()
		router.POST("/api/v1/profile/:userId/photo", authMiddlewareMock, handler.uploadPhoto)

		// Act
		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		part, _ := writer.CreateFormFile("photo", "avatar.jpg")
		_, _ = io.WriteString(part, "fake-image-data")
		writer.Close()

		rr := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/profile/1/photo", body)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		router.ServeHTTP(rr, req)

		// Assert
		assert.Equal(t, http.StatusOK, rr.Code)
		assert.JSONEq(t, `{"avatar_url":"https://example.com/presigned/avatar.jpg"}`, rr.Body.String())
	})
}
func TestCreateProfile(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		// Arrange
		createReq := dto.CreateProfileRequest{FirstName: "New", LastName: "User"}
		expectedID := int64(123)

		mockService := &mockProfileService{
			CreateProfileFunc: func(ctx context.Context, req dto.CreateProfileRequest) (int64, error) {
				assert.Equal(t, createReq, req)
				return expectedID, nil
			},
		}
		handler := NewHandler(mockService, slog.Default(), "secret")
		router := gin.New()
		router.POST("/api/v1/profile", authMiddlewareMock, handler.createProfile)

		// Act
		body, _ := json.Marshal(createReq)
		rr := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/profile", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(rr, req)

		// Assert
		assert.Equal(t, http.StatusCreated, rr.Code)
		assert.JSONEq(t, `{"id":123}`, rr.Body.String())
	})
}

func TestDeletePhoto(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		// Arrange
		mockService := &mockProfileService{
			DeletePhotoFunc: func(ctx context.Context, userID int64) error {
				assert.Equal(t, int64(1), userID)
				return nil
			},
		}
		handler := NewHandler(mockService, slog.Default(), "secret")
		router := gin.New()
		router.DELETE("/api/v1/profile/:userId/photo", authMiddlewareMock, handler.deletePhoto)

		// Act
		rr := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodDelete, "/api/v1/profile/1/photo", nil)
		router.ServeHTTP(rr, req)

		// Assert
		assert.Equal(t, http.StatusNoContent, rr.Code)
		assert.Empty(t, rr.Body.String())
	})
}

func TestBatchGetProfiles(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		// Arrange
		batchReq := dto.BatchGetProfilesRequest{UserIDs: []string{"1", "2"}}
		expectedProfiles := map[string]dto.ProfileResponse{
			"1": {FirstName: "John", LastName: "Doe"},
			"2": {FirstName: "Jane", LastName: "Doe"},
		}

		mockService := &mockProfileService{
			GetProfilesFunc: func(ctx context.Context, ids []int64) (map[string]dto.ProfileResponse, error) {
				assert.ElementsMatch(t, []int64{1, 2}, ids)
				return expectedProfiles, nil
			},
		}
		handler := NewHandler(mockService, slog.Default(), "secret")
		router := gin.New()
		// Этот эндпоинт не имеет :userId в пути, поэтому authMiddlewareMock установит userID=1 по умолчанию,
		// что для этого теста не важно, так как владелец не проверяется.
		router.POST("/api/v1/profiles/batch-get", authMiddlewareMock, handler.batchGetProfiles)

		// Act
		body, _ := json.Marshal(batchReq)
		rr := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/profiles/batch-get", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(rr, req)

		// Assert
		assert.Equal(t, http.StatusOK, rr.Code)
		expectedBody, _ := json.Marshal(dto.BatchGetProfilesResponse{Profiles: expectedProfiles})
		assert.JSONEq(t, string(expectedBody), rr.Body.String())
	})
}
