package storage

import (
	"context"
	"io"
	"time"

	"github.com/stretchr/testify/mock"
)

// MockFileStorage является мок-реализацией интерфейса FileStorage.
type MockFileStorage struct {
	mock.Mock
}

func (m *MockFileStorage) Upload(ctx context.Context, objectName string, reader io.Reader, size int64, contentType string) error {
	args := m.Called(ctx, objectName, reader, size, contentType)
	return args.Error(0)
}

func (m *MockFileStorage) GetPresignedURL(ctx context.Context, objectName string, expires time.Duration) (string, error) {
	args := m.Called(ctx, objectName, expires)
	return args.String(0), args.Error(1)
}

func (m *MockFileStorage) Delete(ctx context.Context, objectName string) error {
	args := m.Called(ctx, objectName)
	return args.Error(0)
}
