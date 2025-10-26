package config

import (
	"os"

	"github.com/joho/godotenv"
)

// PostgresConfig хранит параметры для подключения к базе данных PostgreSQL.
type PostgresConfig struct {
	User     string
	Password string
	Host     string
	Port     string
	DBName   string
}

// SMTPConfig хранит параметры для подключения к SMTP-серверу (MailHog).
type SMTPConfig struct {
	Host   string
	Port   string
	Sender string // Email, от имени которого будут отправляться письма
}

// AppConfig хранит общие параметры приложения.
type AppConfig struct {
	JWTSecret   string // Секретный ключ для подписи JWT
	FrontendURL string // URL фронтенда для генерации ссылок в письмах
}

// Config - это общая структура конфигурации для всего приложения.
type Config struct {
	ServerPort string
	DB         PostgresConfig
	SMTP       SMTPConfig
	App        AppConfig
}

// Load загружает конфигурацию из .env файла и переменных окружения.
func Load() (*Config, error) {
	// Загружаем .env файл, если он существует. Ошибку игнорируем, т.к. в Docker'е переменных может и не быть.
	_ = godotenv.Load()

	cfg := &Config{
		ServerPort: getEnv("USER_SERVICE_PORT", "8080"),
		DB: PostgresConfig{
			User:     os.Getenv("DB_USER"),
			Password: os.Getenv("DB_PASSWORD"),
			Host:     os.Getenv("DB_HOST"),
			Port:     os.Getenv("DB_PORT"),
			DBName:   os.Getenv("DB_NAME"),
		},
		SMTP: SMTPConfig{
			Host:   os.Getenv("SMTP_HOST"),
			Port:   os.Getenv("SMTP_PORT"),
			Sender: os.Getenv("SMTP_SENDER"),
		},
		App: AppConfig{
			JWTSecret:   os.Getenv("JWT_SECRET"),
			FrontendURL: os.Getenv("FRONTEND_URL"),
		},
	}

	return cfg, nil
}

// getEnv - вспомогательная функция для чтения переменных с fallback-значением.
func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
