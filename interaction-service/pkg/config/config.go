package config

import (
	"fmt"
	"log"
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

// Config хранит всю конфигурацию приложения.
type Config struct {
	Env               string
	AppPort           string
	JWTSecret         string
	ProfileServiceURL string
	Postgres          PostgresConfig
}

// LoadConfig загружает конфигурацию из переменных окружения.
func LoadConfig() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		// ИЗМЕНЕНИЕ: Печатаем настоящую ошибку
		log.Printf("Ошибка при загрузке .env файла: %v", err)
	}

	cfg := &Config{
		Env:               os.Getenv("ENV_MODE"),
		AppPort:           os.Getenv("INTERACTION_SERVICE_PORT"),
		JWTSecret:         os.Getenv("JWT_SECRET"),
		ProfileServiceURL: os.Getenv("PROFILE_SERVICE_URL"),
		Postgres: PostgresConfig{
			User:     os.Getenv("DB_USER"),
			Password: os.Getenv("DB_PASSWORD"),
			Host:     os.Getenv("DB_HOST"),
			Port:     os.Getenv("DB_PORT"),
			DBName:   os.Getenv("DB_NAME"),
		},
	}

	// Устанавливаем порт по умолчанию, если он не указан
	if cfg.AppPort == "" {
		cfg.AppPort = "8083"
	}

	// Проверяем наличие обязательных переменных для подключения к БД
	if cfg.Postgres.Host == "" || cfg.Postgres.User == "" || cfg.Postgres.DBName == "" || cfg.Postgres.Password == "" {
		return nil, fmt.Errorf("ошибка: одна или несколько переменных для подключения к БД не установлены (DB_HOST, DB_USER, DB_PASSWORD, DB_NAME)")
	}

	// Проверяем наличие JWT секрета
	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("ошибка: JWT_SECRET не установлен")
	}

	if cfg.ProfileServiceURL == "" {
		return nil, fmt.Errorf("ошибка: PROFILE_SERVICE_URL не установлен")
	}

	return cfg, nil
}
