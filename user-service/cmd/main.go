package main

import (
	"fmt"
	"log"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/handler"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/repository"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/service"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/pkg/config"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/pkg/postgres"
)

// @title User Service API
// @version 1.0
// @description Это API для сервиса пользователей.
// @contact.name API Support
// @contact.email support@example.com
// @host localhost:8080
// @BasePath /api/v1
// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization
func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Ошибка загрузки конфигурации: %v", err)
	}

	if err := runMigrations(cfg.DB); err != nil {
		log.Fatalf("Ошибка применения миграций: %v", err)
	}

	dbPool, err := postgres.NewPostgresDB(cfg.DB)
	if err != nil {
		log.Fatalf("Не удалось подключиться к базе данных: %v", err)
	}
	defer dbPool.Close()

	userRepo := repository.NewPostgresUserRepository(dbPool)
	authService := service.NewAuthService(userRepo, cfg.App.JWTSecret)
	notificationService := service.NewNotificationService(cfg.SMTP, cfg.App.FrontendURL)
	userService := service.NewUserService(userRepo, authService, notificationService)
	userHandler := handler.NewUserHandler(userService)
	authHandler := handler.NewAuthHandler(authService)

	router := handler.SetupRouter(cfg, userHandler, authHandler, authService)

	log.Printf("Сервер запускается на порту :%s", cfg.ServerPort)
	if err := router.Run(fmt.Sprintf(":%s", cfg.ServerPort)); err != nil {
		log.Fatalf("Не удалось запустить сервер: %v", err)
	}
}
