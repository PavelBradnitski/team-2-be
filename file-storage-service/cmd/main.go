package main

import (
	"log"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/internal/config"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/internal/database"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/internal/handler"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/internal/repository"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/internal/service"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/internal/storage"

	"github.com/gin-gonic/gin"

	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	_ "gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/docs"
)

// @title File Storage Service API
// @version 1.0
// @description This is a service for uploading, downloading, and managing files.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.email support@example.com

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8081
// @BasePath /api/v1
func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Ошибка при загрузке конфигурации: %v", err)
	}

	log.Println("Запуск миграций базы данных...")
	database.RunMigrations(cfg.Postgres, cfg.MigrationsPath)

	dbPool, err := repository.NewDBPool(cfg.Postgres)
	if err != nil {
		log.Fatalf("Не удалось подключиться к базе данных: %v", err)
	}
	defer dbPool.Close()
	log.Println("Успешное подключение к базе данных.")

	minioClient, err := storage.NewMinioClient(cfg.Minio)
	if err != nil {
		log.Fatalf("Не удалось инициализировать MinIO клиент: %v", err)
	}
	log.Println("Успешное подключение к MinIO.")

	fileRepo := repository.NewPostgresFileRepository(dbPool)
	fileService := service.NewFileService(fileRepo, minioClient, cfg.Minio)
	fileHandler := handler.NewFileHandler(fileService)

	router := gin.Default()
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	fileHandler.RegisterRoutes(router)

	log.Printf("Запуск сервера на порту :%s", cfg.ServerPort)
	if err := router.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("Не удалось запустить сервер: %v", err)
	}
}
