package storage

import (
	"context"
	"io"
	"time"
)

// FileStorage определяет интерфейс для взаимодействия с объектным хранилищем.
type FileStorage interface {
	Upload(ctx context.Context, objectName string, reader io.Reader, size int64, contentType string) error
	GetPresignedURL(ctx context.Context, objectName string, expires time.Duration) (string, error)
	Delete(ctx context.Context, objectName string) error
}
