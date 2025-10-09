// cmd/main.go
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/go-auth-service/internal/auth"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/go-auth-service/internal/config"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/go-auth-service/internal/database"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/go-auth-service/internal/handlers"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/go-auth-service/internal/middleware"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/go-auth-service/internal/storage"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}
	// 2. Инициализируем JWT ключ и ПРОВЕРЯЕМ его наличие ЗДЕСЬ
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("FATAL: JWT_SECRET environment variable not set")
	}
	// Устанавливаем публичную переменную в пакете auth
	auth.JwtKey = []byte(jwtSecret)
	cfg := config.PostgresConfig{
		User:     os.Getenv("DB_USER"),
		Password: os.Getenv("DB_PASSWORD"),
		Host:     os.Getenv("DB_HOST"),
		Port:     os.Getenv("DB_PORT"),
		DBName:   os.Getenv("DB_NAME"),
	}

	dbpool, err := database.NewConnection(cfg)
	if err != nil {
		log.Fatalf("Не удалось подключиться к базе данных: %v", err)
	}
	defer dbpool.Close()
	userStore := storage.NewPostgresUserStore(dbpool)
	authHandler := handlers.NewAuthHandler(userStore)
	adminHandler := handlers.NewAdminHandler(userStore)

	router := gin.Default()

	public := router.Group("/api/v1")
	{
		public.POST("/login", authHandler.Login)
	}

	admin := router.Group("/api/v1/admin")
	admin.Use(middleware.AuthMiddleware("Администратор"))
	{
		admin.GET("/dashboard", func(c *gin.Context) {
			userID, _ := c.Get("userID")
			c.JSON(http.StatusOK, gin.H{
				"message": "Welcome to the admin dashboard!",
				"user_id": userID,
			})
		})
		admin.POST("/users", adminHandler.CreateUser)
	}

	// Запуск сервера
	serverPort := os.Getenv("SERVER_PORT")
	if serverPort == "" {
		serverPort = "8080"
	}
	log.Printf("Сервер запускается на порту :%s", serverPort)
	if err := router.Run(fmt.Sprintf(":%s", serverPort)); err != nil {
		log.Fatalf("Не удалось запустить сервер: %v", err)
	}
}
