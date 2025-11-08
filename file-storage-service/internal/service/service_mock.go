package service

import (
	"context"
	"mime/multipart"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/internal/dto"
)

// MockFileService является мок-реализацией интерфейса FileService.
type MockFileService struct {
	mock.Mock
}

// UploadFile мокает метод UploadFile.
func (m *MockFileService) UploadFile(ctx context.Context, fileHeader *multipart.FileHeader) (*dto.FileUploadResponse, error) {
	args := m.Called(ctx, fileHeader)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.FileUploadResponse), args.Error(1)
}

// GetFileData мокает метод GetFileData.
func (m *MockFileService) GetFileData(ctx context.Context, id uuid.UUID) (*dto.FileDisplayInfo, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.FileDisplayInfo), args.Error(1)
}

// DeleteFile мокает метод DeleteFile.
func (m *MockFileService) DeleteFile(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}
