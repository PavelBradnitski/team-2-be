package main

import (
	"context"
	"errors"
	"fmt"
	"log"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/clients"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/config"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/handler"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/repository"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	_ "gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/docs"
)

// @title Document Service API
// @version 1.0
// @description This is a service for managing documents.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8082
// @BasePath /api
func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	dbPool, err := repository.NewDBPool(cfg.Postgres)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v", err)
	}
	defer dbPool.Close()

	if err = dbPool.Ping(context.Background()); err != nil {
		log.Fatalf("failed to ping db: %v", err)
	}
	log.Println("Successfully connected to the database!")
	runDBMigrations(cfg.Postgres)

	repo := repository.NewPostgresRepository(dbPool)
	fileClient := clients.NewHTTPFileStorageClient(cfg.FileStorageServiceURL)
	interactionClient := clients.NewHTTPInteractionClient(cfg.InteractionServiceURL)
	userClient := clients.NewMockUserClient(cfg.UserServiceURL) // Используем заглушку
	docService := service.NewDocumentService(repo, fileClient, interactionClient, userClient)
	h := handler.NewHandler(docService, cfg.JWTSecret)

	router := gin.Default()
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	h.RegisterRoutes(router)

	log.Printf("Starting server on port %s", cfg.AppPort)
	if err := router.Run(":" + cfg.AppPort); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}

func runDBMigrations(cfg config.PostgresConfig) {
	dsn := fmt.Sprintf("pgx5://%s:%s@%s:%s/%s?sslmode=disable&x-migrations-table=filestorage_schema_migrations",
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
