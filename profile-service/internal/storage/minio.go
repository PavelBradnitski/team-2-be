package minio

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"time"

	minio "github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/pkg/config"
)

type Client struct {
	client     *minio.Client
	bucketName string
	log        *slog.Logger
}

// NewClient создает и настраивает нашу обертку для MinIO.
func NewClient(cfg config.MinioConfig, log *slog.Logger) (*Client, error) {
	transport, err := minio.DefaultTransport(cfg.UseSSL)
	if err != nil {
		return nil, fmt.Errorf("ошибка создания транспорта MinIO: %w", err)
	}

	transport.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		if cfg.PublicEndpoint != "" && addr == cfg.PublicEndpoint {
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

	clientEndpoint := cfg.Endpoint
	if cfg.PublicEndpoint != "" {
		clientEndpoint = cfg.PublicEndpoint
	}

	officialClient, err := minio.New(clientEndpoint, opts)
	if err != nil {
		return nil, fmt.Errorf("ошибка инициализации MinIO клиента: %w", err)
	}

	return &Client{
		client:     officialClient,
		bucketName: cfg.Bucket,
		log:        log,
	}, nil
}

// BucketExists проверяет существование бакета.
func (c *Client) BucketExists(ctx context.Context, bucketName string) (bool, error) {
	return c.client.BucketExists(ctx, bucketName)
}

// MakeBucket создает новый бакет.
func (c *Client) MakeBucket(ctx context.Context, bucketName string, opts minio.MakeBucketOptions) error {
	return c.client.MakeBucket(ctx, bucketName, opts)
}

// SetBucketPolicy устанавливает политику доступа для бакета.
func (c *Client) SetBucketPolicy(ctx context.Context, bucketName, policy string) error {
	return c.client.SetBucketPolicy(ctx, bucketName, policy)
}

// PutObject загружает объект в хранилище.
func (c *Client) PutObject(ctx context.Context, bucketName, objectName string, reader io.Reader, objectSize int64, opts minio.PutObjectOptions) (minio.UploadInfo, error) {
	return c.client.PutObject(ctx, c.bucketName, objectName, reader, objectSize, opts)
}

// RemoveObject удаляет объект из хранилища.
func (c *Client) RemoveObject(ctx context.Context, bucketName, objectName string, opts minio.RemoveObjectOptions) error {
	return c.client.RemoveObject(ctx, c.bucketName, objectName, opts)
}

// GetPresignedURL генерирует временную ссылку для доступа к объекту.
func (c *Client) GetPresignedURL(ctx context.Context, objectName string, expires time.Duration) (string, error) {
	url, err := c.client.PresignedGetObject(ctx, c.bucketName, objectName, expires, nil)
	if err != nil {
		c.log.Error("ошибка генерации pre-signed URL", "objectName", objectName, "error", err)
		return "", fmt.Errorf("generate presigned url: %w", err)
	}
	return url.String(), nil
}
