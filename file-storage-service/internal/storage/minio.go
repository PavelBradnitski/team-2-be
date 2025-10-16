package storage

import (
	"context"
	"fmt"
	"io"
	"log"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/internal/config"
)

// MinioClient реализует интерфейс FileStorage для MinIO.
type MinioClient struct {
	client     *minio.Client
	bucketName string
}

// NewMinioClient создает и настраивает новый клиент MinIO.
func NewMinioClient(cfg config.MinioConfig) (*MinioClient, error) {
	minioClient, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKeyID, cfg.SecretAccessKey, ""),
		Secure: cfg.UseSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("ошибка при создании клиента MinIO: %w", err)
	}

	// Проверяем, существует ли бакет, и создаем его, если нет.
	ctx := context.Background()
	exists, err := minioClient.BucketExists(ctx, cfg.BucketName)
	if err != nil {
		return nil, fmt.Errorf("ошибка при проверке существования бакета: %w", err)
	}
	if !exists {
		log.Printf("Бакет '%s' не найден, создаем новый.", cfg.BucketName)
		err = minioClient.MakeBucket(ctx, cfg.BucketName, minio.MakeBucketOptions{})
		if err != nil {
			return nil, fmt.Errorf("ошибка при создании бакета: %w", err)
		}
	} else {
		log.Printf("Используем существующий бакет: '%s'", cfg.BucketName)
	}

	return &MinioClient{
		client:     minioClient,
		bucketName: cfg.BucketName,
	}, nil
}

// Upload загружает файл в MinIO.
func (m *MinioClient) Upload(ctx context.Context, objectName string, reader io.Reader, size int64, contentType string) error {
	_, err := m.client.PutObject(ctx, m.bucketName, objectName, reader, size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return fmt.Errorf("ошибка при загрузке файла в MinIO: %w", err)
	}
	return nil
}

// GetPresignedURL генерирует временную ссылку для скачивания файла.
func (m *MinioClient) GetPresignedURL(ctx context.Context, objectName string, expires time.Duration) (string, error) {
	url, err := m.client.PresignedGetObject(ctx, m.bucketName, objectName, expires, nil)
	if err != nil {
		return "", fmt.Errorf("ошибка при генерации pre-signed URL: %w", err)
	}
	return url.String(), nil
}

// Delete удаляет файл из MinIO.
func (m *MinioClient) Delete(ctx context.Context, objectName string) error {
	err := m.client.RemoveObject(ctx, m.bucketName, objectName, minio.RemoveObjectOptions{})
	if err != nil {
		return fmt.Errorf("ошибка при удалении объекта из MinIO: %w", err)
	}
	return nil
}
