package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/internal/config"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/internal/handler"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/internal/repository"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/joho/godotenv"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

func runDBMigrations(cfg config.PostgresConfig) {
	dsn := fmt.Sprintf("pgx5://%s:%s@%s:%s/%s?sslmode=disable&x-migrations-table=document_schema_migrations",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.DBName)

	migrationsPath := "file://migrations"

	m, err := migrate.New(migrationsPath, dsn)
	if err != nil {
		log.Fatalf("Ошибка при инициализации миграций: %v", err)
	}

	if err := m.Up(); err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			log.Println("Миграции не требуются. База данных в актуальном состоянии.")
		} else {
			log.Fatalf("Ошибка при применении миграций: %v", err)
		}
	} else {
		log.Println("Миграции успешно применены.")
	}
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}
	cfg := config.PostgresConfig{
		User:     os.Getenv("DB_USER"),
		Password: os.Getenv("DB_PASSWORD"),
		Host:     os.Getenv("DB_HOST"),
		Port:     os.Getenv("DB_PORT"),
		DBName:   os.Getenv("DB_NAME"),
	}

	minioConfig := config.MinioConfig{
		Endpoint:        os.Getenv("MINIO_ENDPOINT"),
		AccessKeyID:     os.Getenv("MINIO_ACCESS_KEY_ID"),
		SecretAccessKey: os.Getenv("MINIO_SECRET_ACCESS_KEY"),
		BucketName:      os.Getenv("MINIO_BUCKET_NAME"),
		UseSSL:          os.Getenv("MINIO_USE_SSL") == "true",
	}
	serverPort := os.Getenv("FILE_STORAGE_PORT")
	if serverPort == "" {
		serverPort = "8081"
	}

	log.Println("Запуск миграций базы данных...")
	runDBMigrations(cfg)

	dbPool, err := repository.NewDBPool(cfg)
	if err != nil {
		log.Fatalf("Не удалось подключиться к базе данных: %v", err)
	}
	defer dbPool.Close()
	log.Println("Успешное подключение к базе данных.")

	minioClient, err := minio.New(minioConfig.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(minioConfig.AccessKeyID, minioConfig.SecretAccessKey, ""),
		Secure: minioConfig.UseSSL,
	})
	if err != nil {
		log.Fatalf("Не удалось подключиться к MinIO: %v", err)
	}
	log.Println("Успешное подключение к MinIO.")

	// Проверяем, существует ли бакет, и создаем, если нет
	ctx := context.Background()
	exists, err := minioClient.BucketExists(ctx, minioConfig.BucketName)
	if err != nil {
		log.Fatalf("Ошибка при проверке бакета в MinIO: %v", err)
	}
	if !exists {
		err = minioClient.MakeBucket(ctx, minioConfig.BucketName, minio.MakeBucketOptions{})
		if err != nil {
			log.Fatalf("Ошибка при создании бакета в MinIO: %v", err)
		}
		log.Printf("Бакет '%s' успешно создан.", minioConfig.BucketName)
	}

	fileRepo := repository.NewPostgresFileRepository(dbPool)
	fileService := service.NewFileService(fileRepo, minioClient, minioConfig.BucketName)
	fileHandler := handler.NewFileHandler(fileService)

	router := gin.Default()
	fileHandler.RegisterRoutes(router)

	log.Printf("Запуск сервера на порту :%s", serverPort)
	if err := router.Run(":" + serverPort); err != nil {
		log.Fatalf("Не удалось запустить сервер: %v", err)
	}
}
