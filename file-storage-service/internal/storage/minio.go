package storage

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/pkg/config"
)

const (
	newClientOp = "storage.NewMinioClient"
	uplodaOp    = "storage.Upload"
	getURLOp    = "storage.GetPresignedURL"
	deleteOp    = "storage.Delete"
)

// MinioClient реализует интерфейс FileStorage для MinIO.
type MinioClient struct {
	log        *slog.Logger
	client     *minio.Client
	bucketName string
}

// NewMinioClient инициализирует клиент MinIO, настраивает кастомный транспорт
// для подмены адресов и проверяет наличие необходимого бакета.
func NewMinioClient(log *slog.Logger, cfg *config.Config) (FileStorage, error) {
	transport, err := minio.DefaultTransport(cfg.Minio.UseSSL)
	if err != nil {
		log.Error("ошибка создания транспорта MinIO", slog.String("op", newClientOp), slog.Any("error", err))
		return nil, fmt.Errorf("%s: %w", newClientOp, err)
	}

	transport.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		if addr == cfg.Minio.PublicEndpoint {
			addr = cfg.Minio.Endpoint
		}
		return (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext(ctx, network, addr)
	}

	opts := &minio.Options{
		Creds:     credentials.NewStaticV4(cfg.Minio.AccessKeyID, cfg.Minio.SecretAccessKey, ""),
		Secure:    cfg.Minio.UseSSL,
		Transport: transport,
	}

	minioClient, err := minio.New(cfg.Minio.PublicEndpoint, opts)
	if err != nil {
		log.Error("ошибка инициализации MinIO клиента", slog.String("op", newClientOp), slog.Any("error", err))
		return nil, fmt.Errorf("%s: %w", newClientOp, err)
	}

	// Проверяем и создаем бакет при старте
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	exists, err := minioClient.BucketExists(ctx, cfg.Minio.BucketName)
	if err != nil {
		log.Error("ошибка проверки существования бакета", slog.String("op", newClientOp), slog.String("bucket", cfg.Minio.BucketName), slog.Any("error", err))
		return nil, fmt.Errorf("%s: %w", newClientOp, err)
	}
	if !exists {
		err = minioClient.MakeBucket(ctx, cfg.Minio.BucketName, minio.MakeBucketOptions{})
		if err != nil {
			log.Error("ошибка создания бакета", slog.String("op", newClientOp), slog.String("bucket", cfg.Minio.BucketName), slog.Any("error", err))
			return nil, fmt.Errorf("%s: %w", newClientOp, err)
		}
		log.Info("бакет успешно создан", slog.String("bucket", cfg.Minio.BucketName))
	}

	return &MinioClient{
		log:        log,
		client:     minioClient,
		bucketName: cfg.Minio.BucketName,
	}, nil
}

// Upload загружает файл в MinIO.
func (m *MinioClient) Upload(ctx context.Context, objectName string, reader io.Reader, size int64, contentType string) error {
	_, err := m.client.PutObject(ctx, m.bucketName, objectName, reader, size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		m.log.Error("ошибка загрузки объекта", slog.String("op", uplodaOp), slog.String("objectName", objectName), slog.Any("error", err))
		return fmt.Errorf("%s: %w", uplodaOp, err)
	}
	return nil
}

// GetPresignedURL генерирует временную ссылку для скачивания файла.
func (m *MinioClient) GetPresignedURL(ctx context.Context, objectName string, expires time.Duration) (string, error) {
	url, err := m.client.PresignedGetObject(ctx, m.bucketName, objectName, expires, nil)
	if err != nil {
		m.log.Error("ошибка генерации pre-signed URL", slog.String("op", getURLOp), slog.String("objectName", objectName), slog.Any("error", err))
		return "", fmt.Errorf("%s: %w", getURLOp, err)
	}
	return url.String(), nil
}

// Delete удаляет файл из MinIO.
func (m *MinioClient) Delete(ctx context.Context, objectName string) error {
	err := m.client.RemoveObject(ctx, m.bucketName, objectName, minio.RemoveObjectOptions{})
	if err != nil {
		m.log.Error("ошибка удаления объекта", slog.String("op", deleteOp), slog.String("objectName", objectName), slog.Any("error", err))
		return fmt.Errorf("%s: %w", deleteOp, err)
	}
	return nil
}
