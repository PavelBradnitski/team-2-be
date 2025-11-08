package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/internal/dto"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/internal/service"
)

// setupTest создает окружение для теста: мок сервиса, хендлер и gin-роутер.
func setupTest() (*service.MockFileService, *FileHandler, *gin.Engine) {
	mockService := new(service.MockFileService)
	// Используем логгер, который ничего не выводит, чтобы не засорять тесты
	discardLogger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := &FileHandler{
		log:     discardLogger,
		service: mockService,
		// JWT-секрет для тестов не важен, так как мы не тестируем саму middleware
		jwtSecret: "test-secret",
	}

	gin.SetMode(gin.TestMode)
	router := gin.Default()

	// Регистрируем роуты без middleware аутентификации, чтобы тестировать только логику хендлера
	group := router.Group("/api/v1/files")
	{
		group.POST("", handler.uploadFile)
		group.GET("/:id", handler.getFile)
		group.DELETE("/:id", handler.deleteFile)
	}

	return mockService, handler, router
}

func TestFileHandler_getFile(t *testing.T) {
	mockService, _, router := setupTest()
	testID := uuid.New()

	t.Run("Success", func(t *testing.T) {
		// Arrange: настраиваем мок
		expectedResponse := &dto.FileDisplayInfo{
			URL:      "http://example.com/file.pdf",
			FileName: "test.pdf",
			FileSize: 12345,
		}
		mockService.On("GetFileData", mock.Anything, testID).Return(expectedResponse, nil).Once()

		// Act: выполняем запрос
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/api/v1/files/"+testID.String(), nil)
		router.ServeHTTP(w, req)

		// Assert: проверяем результат
		assert.Equal(t, http.StatusOK, w.Code)

		var actualResponse dto.FileDisplayInfo
		err := json.Unmarshal(w.Body.Bytes(), &actualResponse)
		require.NoError(t, err)
		assert.Equal(t, expectedResponse, &actualResponse)

		mockService.AssertExpectations(t)
	})

	t.Run("Not Found", func(t *testing.T) {
		// Arrange
		mockService.On("GetFileData", mock.Anything, testID).Return(nil, pgx.ErrNoRows).Once()

		// Act
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/api/v1/files/"+testID.String(), nil)
		router.ServeHTTP(w, req)

		// Assert
		assert.Equal(t, http.StatusNotFound, w.Code)
		mockService.AssertExpectations(t)
	})

	t.Run("Invalid ID", func(t *testing.T) {
		// Act
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodGet, "/api/v1/files/invalid-uuid", nil)
		router.ServeHTTP(w, req)

		// Assert
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestFileHandler_deleteFile(t *testing.T) {
	mockService, _, router := setupTest()
	testID := uuid.New()

	t.Run("Success", func(t *testing.T) {
		// Arrange
		mockService.On("DeleteFile", mock.Anything, testID).Return(nil).Once()

		// Act
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodDelete, "/api/v1/files/"+testID.String(), nil)
		router.ServeHTTP(w, req)

		// Assert
		assert.Equal(t, http.StatusOK, w.Code)

		var resp gin.H
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, "Файл успешно удален", resp["message"])

		mockService.AssertExpectations(t)
	})

	t.Run("Not Found", func(t *testing.T) {
		// Arrange
		mockService.On("DeleteFile", mock.Anything, testID).Return(pgx.ErrNoRows).Once()

		// Act
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodDelete, "/api/v1/files/"+testID.String(), nil)
		router.ServeHTTP(w, req)

		// Assert
		assert.Equal(t, http.StatusNotFound, w.Code)
		mockService.AssertExpectations(t)
	})
}

func TestFileHandler_uploadFile(t *testing.T) {
	mockService, _, router := setupTest()

	t.Run("Success", func(t *testing.T) {
		// Arrange
		expectedResponse := &dto.FileUploadResponse{
			ID:           uuid.New(),
			OriginalName: "test.pdf",
			MIMEType:     "application/pdf",
			SizeBytes:    123,
			CreatedAt:    time.Now(),
		}
		// Мы используем mock.Anything, так как сравнивать *multipart.FileHeader сложно
		mockService.On("UploadFile", mock.Anything, mock.AnythingOfType("*multipart.FileHeader")).Return(expectedResponse, nil).Once()

		// Создаем multipart-тело запроса
		body := new(bytes.Buffer)
		writer := multipart.NewWriter(body)
		part, err := writer.CreateFormFile("file", "test.pdf")
		require.NoError(t, err)
		_, err = part.Write([]byte("dummy content"))
		require.NoError(t, err)
		err = writer.Close()
		require.NoError(t, err)

		// Act
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/files", body)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		router.ServeHTTP(w, req)

		// Assert
		assert.Equal(t, http.StatusCreated, w.Code)

		var actualResponse dto.FileUploadResponse
		err = json.Unmarshal(w.Body.Bytes(), &actualResponse)
		require.NoError(t, err)
		// Сравниваем поля по отдельности, так как время может немного отличаться
		assert.Equal(t, expectedResponse.ID, actualResponse.ID)
		assert.Equal(t, expectedResponse.OriginalName, actualResponse.OriginalName)

		mockService.AssertExpectations(t)
	})

	t.Run("Service Error", func(t *testing.T) {
		// Arrange
		mockService.On("UploadFile", mock.Anything, mock.AnythingOfType("*multipart.FileHeader")).Return(nil, errors.New("internal server error")).Once()

		body := new(bytes.Buffer)
		writer := multipart.NewWriter(body)
		part, _ := writer.CreateFormFile("file", "test.pdf")
		part.Write([]byte("dummy"))
		writer.Close()

		// Act
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/api/v1/files", body)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		router.ServeHTTP(w, req)

		// Assert
		assert.Equal(t, http.StatusInternalServerError, w.Code)
		mockService.AssertExpectations(t)
	})
}
