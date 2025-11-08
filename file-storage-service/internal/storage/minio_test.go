package storage_test

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/internal/storage"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/pkg/config"
)

var (
	testConfig *config.Config
	testLogger *slog.Logger
)

// TestMain - это специальная функция, которая выполняется один раз для всего пакета.
func TestMain(m *testing.M) {
	ctx := context.Background()
	testLogger = slog.New(slog.NewTextHandler(io.Discard, nil))

	req := testcontainers.ContainerRequest{
		Image:        "quay.io/minio/minio:latest",
		ExposedPorts: []string{"9000/tcp"},
		Cmd:          []string{"server", "/data"},
		Env: map[string]string{
			"MINIO_ROOT_USER":     "minioadmin",
			"MINIO_ROOT_PASSWORD": "minioadmin",
		},
		WaitingFor: wait.ForLog("API:").WithStartupTimeout(1 * time.Minute),
	}

	minioContainer, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		fmt.Printf("не удалось запустить контейнер MinIO: %s", err)
		os.Exit(1)
	}
	defer func() {
		if err := minioContainer.Terminate(ctx); err != nil {
			fmt.Printf("не удалось остановить контейнер MinIO: %s", err)
		}
	}()

	host, err := minioContainer.Host(ctx)
	if err != nil {
		fmt.Printf("не удалось получить хост контейнера: %s", err)
		os.Exit(1)
	}
	port, err := minioContainer.MappedPort(ctx, "9000")
	if err != nil {
		fmt.Printf("не удалось получить порт контейнера: %s", err)
		os.Exit(1)
	}
	endpoint := fmt.Sprintf("%s:%s", host, port.Port())
	testConfig = &config.Config{
		Minio: config.MinioConfig{
			Endpoint:        endpoint,
			PublicEndpoint:  endpoint,
			AccessKeyID:     "minioadmin",
			SecretAccessKey: "minioadmin",
			BucketName:      "test-bucket-" + uuid.NewString(),
			UseSSL:          false,
		},
	}

	code := m.Run()
	os.Exit(code)
}

func TestMinioClient_Lifecycle(t *testing.T) {
	client, err := storage.NewMinioClient(testLogger, testConfig)
	require.NoError(t, err)

	ctx := context.Background()
	objectName := "test-object-" + uuid.NewString() + ".txt"
	fileContent := "hello world"
	fileSize := int64(len(fileContent))

	// --- 1. Тест Upload ---
	t.Run("should upload a file successfully", func(t *testing.T) {
		// Act
		err := client.Upload(ctx, objectName, strings.NewReader(fileContent), fileSize, "text/plain")

		// Assert
		assert.NoError(t, err)
	})

	// --- 2. Тест GetPresignedURL ---
	var presignedURL string
	t.Run("should get a valid presigned URL", func(t *testing.T) {
		// Act
		url, err := client.GetPresignedURL(ctx, objectName, 5*time.Minute)

		// Assert
		assert.NoError(t, err)
		require.NotEmpty(t, url)
		assert.Contains(t, url, testConfig.Minio.BucketName)
		assert.Contains(t, url, objectName)
		presignedURL = url
	})

	// --- 3. Проверка доступности файла по ссылке ---
	t.Run("should be able to download the file via presigned URL", func(t *testing.T) {
		require.NotEmpty(t, presignedURL, "presigned URL should not be empty")

		// Act
		resp, err := http.Get(presignedURL)
		require.NoError(t, err)
		defer resp.Body.Close()

		// Assert
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		assert.Equal(t, fileContent, string(body))
	})

	// --- 4. Тест Delete ---
	t.Run("should delete the file successfully", func(t *testing.T) {
		// Act
		err := client.Delete(ctx, objectName)
		assert.NoError(t, err)

		// --- ИЗМЕНЕНО: Правильная проверка удаления ---
		// Пытаемся скачать файл по старой ссылке. Должны получить 404 Not Found.
		require.NotEmpty(t, presignedURL, "presigned URL must exist from previous test")

		resp, err := http.Get(presignedURL)
		require.NoError(t, err)
		defer resp.Body.Close()

		// Assert: Проверяем, что сервер вернул ошибку, что объекта больше нет
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})
}
