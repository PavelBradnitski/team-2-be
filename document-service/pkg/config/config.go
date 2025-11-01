package config

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

type PostgresConfig struct {
	User     string
	Password string
	Host     string
	Port     string
	DBName   string
}

type Config struct {
	AppPort               string
	Postgres              PostgresConfig
	JWTSecret             string
	FileStorageServiceURL string
	UserServiceURL        string
	InteractionServiceURL string
	CategoryServiceURL    string
	Env                   string
}

func LoadConfig() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, reading from environment variables")
	}

	cfg := &Config{
		AppPort:               os.Getenv("DOCUMENT_SERVICE_PORT"),
		JWTSecret:             os.Getenv("JWT_SECRET"),
		FileStorageServiceURL: os.Getenv("FILE_STORAGE_SERVICE_URL"),
		UserServiceURL:        os.Getenv("USER_SERVICE_URL"),
		InteractionServiceURL: os.Getenv("INTERACTION_SERVICE_URL"),
		CategoryServiceURL:    os.Getenv("CATEGORY_SERVICE_URL"),
		Env:                   os.Getenv("ENV_MODE"),
		Postgres: PostgresConfig{
			User:     os.Getenv("DB_USER"),
			Password: os.Getenv("DB_PASSWORD"),
			Host:     os.Getenv("DB_HOST"),
			Port:     os.Getenv("DB_PORT"),
			DBName:   os.Getenv("DB_NAME"),
		},
	}

	if cfg.AppPort == "" {
		cfg.AppPort = "8082"
	}

	if cfg.Postgres.Host == "" || cfg.Postgres.User == "" || cfg.Postgres.DBName == "" {
		return nil, fmt.Errorf("error: one or more database variables are not set")
	}
	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("error: JWT_SECRET is not set")
	}
	if cfg.FileStorageServiceURL == "" {
		return nil, fmt.Errorf("error: FILE_STORAGE_SERVICE_URL is not set")
	}
	if cfg.UserServiceURL == "" {
		return nil, fmt.Errorf("error: USER_SERVICE_URL is not set")
	}
	if cfg.InteractionServiceURL == "" {
		return nil, fmt.Errorf("error: INTERACTION_SERVICE_URL is not set")
	}
	return cfg, nil
}
