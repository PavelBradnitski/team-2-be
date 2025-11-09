package config

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type PostgresConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
}

type MinioConfig struct {
	Endpoint        string
	AccessKeyID     string
	SecretAccessKey string
	UseSSL          bool
	Bucket          string
	PublicEndpoint  string
}

type Config struct {
	AppPort        string
	Env            string
	JWTSecret      string
	UserServiceURL string
	Postgres       PostgresConfig
	Minio          MinioConfig
}

func LoadConfig() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		log.Println("profile-service: .env file not found, reading from environment")
	}

	useSSL, _ := strconv.ParseBool(getEnv("MINIO_USE_SSL", "false"))

	cfg := &Config{
		AppPort:        getEnv("PROFILE_SERVICE_PORT", "8084"),
		Env:            getEnv("ENV_MODE", "dev"),
		JWTSecret:      os.Getenv("JWT_SECRET_KEY"),
		UserServiceURL: os.Getenv("USER_SERVICE_URL"),
		Postgres: PostgresConfig{
			Host:     os.Getenv("DB_HOST"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     os.Getenv("DB_USER"),
			Password: os.Getenv("DB_PASSWORD"),
			DBName:   os.Getenv("DB_NAME"),
		},
		Minio: MinioConfig{
			Endpoint:        os.Getenv("MINIO_ENDPOINT"),
			AccessKeyID:     os.Getenv("MINIO_ACCESS_KEY_ID"),
			SecretAccessKey: os.Getenv("MINIO_SECRET_ACCESS_KEY"),
			UseSSL:          useSSL,
			Bucket:          os.Getenv("PROFILE_MINIO_BUCKET_NAME"),
			PublicEndpoint:  os.Getenv("MINIO_PUBLIC_ENDPOINT"),
		},
	}

	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET_KEY is not set")
	}
	if err := validatePostgres(cfg.Postgres); err != nil {
		return nil, err
	}
	if err := validateMinio(cfg.Minio); err != nil {
		return nil, err
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func validatePostgres(cfg PostgresConfig) error {
	if cfg.Host == "" || cfg.User == "" || cfg.DBName == "" {
		return fmt.Errorf("database configuration is incomplete")
	}
	return nil
}

func validateMinio(cfg MinioConfig) error {
	if cfg.Endpoint == "" {
		return fmt.Errorf("MINIO_ENDPOINT is not set")
	}
	if cfg.AccessKeyID == "" || cfg.SecretAccessKey == "" {
		return fmt.Errorf("minio credentials are not set")
	}
	if cfg.Bucket == "" {
		return fmt.Errorf("MINIO_BUCKET_NAME is not set")
	}
	return nil
}
