package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http/httptest"
	"net/textproto"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/internal/models"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/internal/repository"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/internal/storage"
)

// setupServiceTest создает окружение для теста: моки и экземпляр сервиса.
func setupServiceTest() (*repository.MockFileRepository, *storage.MockFileStorage, FileService) {
	mockRepo := new(repository.MockFileRepository)
	mockStorage := new(storage.MockFileStorage)
	discardLogger := slog.New(slog.NewTextHandler(io.Discard, nil))

	service := NewFileService(discardLogger, mockRepo, mockStorage)
	return mockRepo, mockStorage, service
}

func createTestFileHeader(t *testing.T, filename, contentType, content string) *multipart.FileHeader {
	body := new(bytes.Buffer)
	writer := multipart.NewWriter(body)

	h := make(textproto.MIMEHeader)
	h.Set("Content-Disposition",
		fmt.Sprintf(`form-data; name="%s"; filename="%s"`, "file", filename))
	h.Set("Content-Type", contentType)

	part, err := writer.CreatePart(h)
	require.NoError(t, err)

	_, err = part.Write([]byte(content))
	require.NoError(t, err)

	require.NoError(t, writer.Close())

	req := httptest.NewRequest("POST", "/upload", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	require.NoError(t, req.ParseMultipartForm(10<<20)) // 10 MB

	_, header, err := req.FormFile("file")
	require.NoError(t, err)

	return header
}

// TestFileService_GetFileData_Success проверяет успешный сценарий.
func TestFileService_GetFileData_Success(t *testing.T) {
	mockRepo, mockStorage, service := setupServiceTest()
	ctx := context.Background()
	testID := uuid.New()

	testFile := &models.File{
		ID:           testID,
		OriginalName: "test.pdf",
		StoredName:   "some-stored-name.pdf",
		SizeBytes:    12345,
	}

	// Arrange
	expectedURL := "http://example.com/presigned-url"
	mockRepo.On("FindByID", ctx, testID).Return(testFile, nil).Once()
	mockStorage.On("GetPresignedURL", ctx, testFile.StoredName, time.Hour*1).Return(expectedURL, nil).Once()

	// Act
	result, err := service.GetFileData(ctx, testID)

	// Assert
	assert.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, expectedURL, result.URL)
	assert.Equal(t, testFile.OriginalName, result.FileName)
	mockRepo.AssertExpectations(t)
	mockStorage.AssertExpectations(t)
}

// TestFileService_GetFileData_NotFound проверяет случай, когда файл не найден.
func TestFileService_GetFileData_NotFound(t *testing.T) {
	mockRepo, mockStorage, service := setupServiceTest()
	ctx := context.Background()
	testID := uuid.New()

	// Arrange
	mockRepo.On("FindByID", ctx, testID).Return(nil, pgx.ErrNoRows).Once()

	// Act
	result, err := service.GetFileData(ctx, testID)

	// Assert
	assert.Nil(t, result)
	assert.ErrorIs(t, err, pgx.ErrNoRows)
	mockRepo.AssertExpectations(t)

	mockStorage.AssertNotCalled(t, "GetPresignedURL", mock.Anything, mock.Anything, mock.Anything)
}

func TestFileService_DeleteFile(t *testing.T) {
	mockRepo, mockStorage, service := setupServiceTest()
	ctx := context.Background()
	testID := uuid.New()

	testFile := &models.File{
		ID:         testID,
		StoredName: "some-stored-name.pdf",
	}

	t.Run("Success", func(t *testing.T) {
		// Arrange
		mockRepo.On("FindByID", ctx, testID).Return(testFile, nil).Once()
		mockStorage.On("Delete", ctx, testFile.StoredName).Return(nil).Once()
		mockRepo.On("DeleteByID", ctx, testID).Return(nil).Once()

		// Act
		err := service.DeleteFile(ctx, testID)

		// Assert
		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
		mockStorage.AssertExpectations(t)
	})

	t.Run("Storage Delete Fails (non-blocking)", func(t *testing.T) {
		// Arrange
		mockRepo.On("FindByID", ctx, testID).Return(testFile, nil).Once()
		mockStorage.On("Delete", ctx, testFile.StoredName).Return(errors.New("minio is down")).Once()
		mockRepo.On("DeleteByID", ctx, testID).Return(nil).Once()

		// Act
		err := service.DeleteFile(ctx, testID)

		// Assert
		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
		mockStorage.AssertExpectations(t)
	})
}

func TestFileService_UploadFile(t *testing.T) {
	mockRepo, mockStorage, service := setupServiceTest()
	ctx := context.Background()
	testFileHeader := createTestFileHeader(t, "test.pdf", "application/pdf", "dummy content")

	t.Run("Success", func(t *testing.T) {
		// Arrange
		mockStorage.On(
			"Upload", ctx, mock.AnythingOfType("string"), mock.Anything, testFileHeader.Size, "application/pdf",
		).Return(nil).Once()

		mockRepo.On(
			"Save", ctx, mock.AnythingOfType("*models.File"),
		).Return(nil).Once()

		// Act
		result, err := service.UploadFile(ctx, testFileHeader)

		// Assert
		assert.NoError(t, err)
		require.NotNil(t, result)
		assert.Equal(t, testFileHeader.Filename, result.OriginalName)
		mockRepo.AssertExpectations(t)
		mockStorage.AssertExpectations(t)
	})

	t.Run("Repo Save Fails with Rollback", func(t *testing.T) {
		// Arrange
		mockStorage.On(
			"Upload", ctx, mock.AnythingOfType("string"), mock.Anything, testFileHeader.Size, "application/pdf",
		).Return(nil).Once()

		mockRepo.On(
			"Save", ctx, mock.AnythingOfType("*models.File"),
		).Return(errors.New("db connection lost")).Once()

		mockStorage.On(
			"Delete", ctx, mock.AnythingOfType("string"),
		).Return(nil).Once()

		// Act
		result, err := service.UploadFile(ctx, testFileHeader)

		// Assert
		assert.Nil(t, result)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "db connection lost")
		mockRepo.AssertExpectations(t)
		mockStorage.AssertExpectations(t)
	})
}
