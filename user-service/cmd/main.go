package main

import (
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"

	"github.com/gin-contrib/cors"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	_ "gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/docs"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/handler"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/models"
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

	smtpCfg := config.SMTPConfig{
		Host:   os.Getenv("SMTP_HOST"),
		Port:   os.Getenv("SMTP_PORT"),
		Sender: os.Getenv("SMTP_SENDER"),
	}

	appCfg := config.AppConfig{
		JWTSecret:   os.Getenv("JWT_SECRET"),
		FrontendURL: os.Getenv("FRONTEND_URL"),
	}
	dbPool, err := postgres.NewPostgresDB(cfg)
	if err != nil {
		log.Fatalf("Не удалось подключиться к базе данных: %v", err)
	}
	defer dbPool.Close()
	dbUrl := "pgx5://" + os.Getenv("DB_USER") + ":" + os.Getenv("DB_PASSWORD") + "@" + os.Getenv("DB_HOST") + ":" + os.Getenv("DB_PORT") + "/" + os.Getenv("DB_NAME") + "?sslmode=disable&x-migrations-table=user_schema_migrations"
	m, err := migrate.New(
		"file://migrations",
		dbUrl,
	)
	if err != nil {
		log.Fatalf("не удалось создать экземпляр миграции: %v", err)
	}

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		log.Fatalf("не удалось применить миграции: %v", err)
	} else if errors.Is(err, migrate.ErrNoChange) {
		log.Println("Изменений в базе данных нет, миграции актуальны.")
	} else {
		log.Println("Миграции успешно применены.")
	}

	userRepo := repository.NewPostgresUserRepository(dbPool)
	authService := service.NewAuthService(userRepo, appCfg.JWTSecret)
	notificationService := service.NewNotificationService(smtpCfg, appCfg.FrontendURL)
	userService := service.NewUserService(userRepo, authService, notificationService)
	userHandler := handler.NewUserHandler(userService)
	authHandler := handler.NewAuthHandler(authService)

	router := gin.Default()
	// Настройка CORS
	config := cors.DefaultConfig()
	config.AllowOrigins = []string{os.Getenv("FRONTEND_URL")}
	config.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization"}
	config.AllowCredentials = true
	router.Use(cors.New(config))

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	api := router.Group("/api/v1")
	{
		authAPI := api.Group("/auth")
		{
			authAPI.POST("/set-password", authHandler.SetPassword)
			authAPI.POST("/login", authHandler.Login)
		}

		usersAPI := api.Group("/users")
		usersAPI.Use(handler.AuthMiddleware(authService))
		{
			// GET /users - доступен всем авторизованным пользователям
			usersAPI.GET("", userHandler.ListUsers)

			// POST /users - доступен ТОЛЬКО Администраторам
			usersAPI.POST("", handler.RoleAuthMiddleware(models.RoleAdmin), userHandler.CreateUser)

			// PUT /users/:id/role - доступен ТОЛЬКО Администраторам
			usersAPI.PUT("/:id/role", handler.RoleAuthMiddleware(models.RoleAdmin), userHandler.UpdateUserRole)
		}
	}

	serverPort := os.Getenv("USER_SERVICE_PORT")
	if serverPort == "" {
		serverPort = "8080"
	}
	log.Printf("Сервер запускается на порту :%s", serverPort)
	if err := router.Run(fmt.Sprintf(":%s", serverPort)); err != nil {
		log.Fatalf("Не удалось запустить сервер: %v", err)
	}
}
