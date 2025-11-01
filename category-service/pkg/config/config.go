package config

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

type PostgresConfig struct {
	User, Password, Host, Port, DBName string
}

type Config struct {
	AppPort   string
	Env       string
	JWTSecret string
	Postgres  PostgresConfig
}

func LoadConfig() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, reading from environment variables")
	}
	cfg := &Config{
		AppPort:   os.Getenv("CATEGORY_SERVICE_PORT"),
		Env:       os.Getenv("ENV_MODE"),
		JWTSecret: os.Getenv("JWT_SECRET"),
		Postgres: PostgresConfig{
			User:     os.Getenv("DB_USER"),
			Password: os.Getenv("DB_PASSWORD"),
			Host:     os.Getenv("DB_HOST"),
			Port:     os.Getenv("DB_PORT"),
			DBName:   os.Getenv("DB_NAME"),
		},
	}
	if cfg.AppPort == "" {
		cfg.AppPort = "8084" // Порт по умолчанию
	}
	if cfg.Postgres.Host == "" {
		return nil, fmt.Errorf("error: DB_HOST is not set")
	}
	return cfg, nil
}
