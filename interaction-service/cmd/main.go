package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	_ "gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/interaction-service/docs"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/interaction-service/internal/config"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/interaction-service/internal/handler"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/interaction-service/internal/repository"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/interaction-service/internal/service"
)

// @title Interaction Service API
// @version 1.0
// @description This service handles user interactions with documents, such as likes, comments, and read statuses.
// @description Note: The 'Try it out' feature for authorized endpoints requires a JWT token.
// @description Prefix your token with 'Bearer ' (e.g., 'Bearer eyJhbGciOi...').

// @contact.name API Support
// @contact.url http://www.example.com/support
// @contact.email support@example.com

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8083
// @BasePath /

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization
// @description JWT authorization token. Example: "Bearer {token}"
func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Ошибка при загрузке конфигурации: %v", err)
	}

	runDBMigrations(cfg.Postgres)

	dbPool, err := repository.NewDBPool(cfg.Postgres)
	if err != nil {
		log.Fatalf("Не удалось подключиться к базе данных: %v", err)
	}
	defer dbPool.Close()

	repo := repository.NewPostgresRepository(dbPool)
	svc := service.NewInteractionService(repo)
	h := handler.NewHandler(svc, cfg.JWTSecret)

	router := gin.Default()
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	h.RegisterRoutes(router)

	srv := &http.Server{
		Addr:    ":" + cfg.AppPort,
		Handler: router,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Ошибка запуска сервера: %s\n", err)
		}
	}()

	log.Printf("Сервер запущен на порту %s", cfg.AppPort)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Сервер останавливается...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Ошибка при остановке сервера: %v", err)
	}

	log.Println("Сервер успешно остановлен.")
}

// runDBMigrations выполняет миграции базы данных.
func runDBMigrations(cfg config.PostgresConfig) {
	dsn := fmt.Sprintf("pgx5://%s:%s@%s:%s/%s?sslmode=disable&x-migrations-table=interactions_schema_migrations",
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
