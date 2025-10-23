package storage

import (
	"context"
	"fmt"
	"io"
	"log"
	"net"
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

// NewMinioClient инициализирует клиент MinIO, настраивает кастомный транспорт
// для подмены адресов и проверяет наличие необходимого бакета.
func NewMinioClient(cfg config.MinioConfig) (*minio.Client, error) {
	transport, err := minio.DefaultTransport(cfg.UseSSL)
	if err != nil {
		log.Fatalf("Ошибка создания транспорта MinIO: %v", err)
	}

	// Переопределяем функцию DialContext для подмены адреса.
	// Это позволяет генерировать URL для внешнего доступа (PublicEndpoint),
	// но подключаться к внутреннему адресу в Docker/Kubernetes (Endpoint).
	transport.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		if addr == cfg.PublicEndpoint {
			addr = cfg.Endpoint
		}
		return (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext(ctx, network, addr)
	}

	opts := &minio.Options{
		Creds:     credentials.NewStaticV4(cfg.AccessKeyID, cfg.SecretAccessKey, ""),
		Secure:    cfg.UseSSL,
		Transport: transport,
	}

	minioClient, err := minio.New(cfg.PublicEndpoint, opts)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	exists, err := minioClient.BucketExists(ctx, cfg.BucketName)
	if err != nil {
		return nil, err
	}
	if !exists {
		err = minioClient.MakeBucket(ctx, cfg.BucketName, minio.MakeBucketOptions{})
		if err != nil {
			return nil, err
		}
		log.Printf("Бакет '%s' успешно создан.", cfg.BucketName)
	}

	return minioClient, nil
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
