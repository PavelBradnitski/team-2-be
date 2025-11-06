package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type AppConfig struct {
	FrontendURL string
}

// Config хранит всю конфигурацию приложения.
type Config struct {
	App                   AppConfig
	GatewayPort           string
	UserServiceURL        string
	ProfileServiceURL     string
	FileStorageServiceURL string
	DocumentServiceURL    string
	InteractionServiceURL string
	CategoryServiceURL    string
	JWTSecret             string
}

// Load загружает конфигурацию из .env файла.
func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	return &Config{
		App: AppConfig{
			FrontendURL: getEnv("FRONTEND_URL", "http://localhost:5173"), // <-- Добавлено
		},
		GatewayPort:           getEnv("GATEWAY_PORT", "8000"),
		UserServiceURL:        getEnv("USER_SERVICE_URL", "http://localhost:8080"),
		ProfileServiceURL:     getEnv("PROFILE_SERVICE_URL", "http://localhost:8084"), // <-- Добавлено
		FileStorageServiceURL: getEnv("FILE_STORAGE_SERVICE_URL", "http://localhost:8081"),
		DocumentServiceURL:    getEnv("DOCUMENT_SERVICE_URL", "http://localhost:8082"),
		InteractionServiceURL: getEnv("INTERACTION_SERVICE_URL", "http://localhost:8083"),
		CategoryServiceURL:    getEnv("CATEGORY_SERVICE_URL", "http://localhost:8085"), // <-- Добавлено
		JWTSecret:             getEnv("JWT_SECRET", ""),
	}
}

// Вспомогательная функция для получения переменной окружения с значением по умолчанию.
func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	if fallback == "" {
		log.Fatalf("FATAL: Environment variable %s is not set.", key)
	}
	return fallback
}
