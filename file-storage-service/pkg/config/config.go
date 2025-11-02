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

// MinioConfig хранит параметры для подключения к MinIO.
type MinioConfig struct {
	Endpoint        string // Внутренний адрес
	PublicEndpoint  string // Внешний адрес
	AccessKeyID     string
	SecretAccessKey string
	BucketName      string
	UseSSL          bool // false для локальной разработки
}

// Config содержит всю конфигурацию приложения.
type Config struct {
	Env            string
	ServerPort     string
	MigrationsPath string
	Postgres       PostgresConfig
	Minio          MinioConfig
}

// Load загружает конфигурацию из переменных окружения.
func Load() (*Config, error) {
	// Загружаем .env файл, если он существует. Ошибку игнорируем, т.к. в Docker'е переменных может и не быть.
	_ = godotenv.Load()

	port := os.Getenv("FILE_STORAGE_PORT")
	if port == "" {
		port = "8081"
	}

	migrationsPath := os.Getenv("MIGRATIONS_PATH")
	if migrationsPath == "" {
		migrationsPath = "migrations"
	}

	cfg := &Config{
		ServerPort:     port,
		MigrationsPath: migrationsPath,
		Env:            os.Getenv("ENV_MODE"),
		Postgres: PostgresConfig{
			User:     os.Getenv("DB_USER"),
			Password: os.Getenv("DB_PASSWORD"),
			Host:     os.Getenv("DB_HOST"),
			Port:     os.Getenv("DB_PORT"),
			DBName:   os.Getenv("DB_NAME"),
		},
		Minio: MinioConfig{
			Endpoint:        os.Getenv("MINIO_ENDPOINT"),
			PublicEndpoint:  os.Getenv("MINIO_PUBLIC_ENDPOINT"),
			AccessKeyID:     os.Getenv("MINIO_ACCESS_KEY_ID"),
			SecretAccessKey: os.Getenv("MINIO_SECRET_ACCESS_KEY"),
			BucketName:      os.Getenv("FILE_MINIO_BUCKET_NAME"),
			UseSSL:          os.Getenv("MINIO_USE_SSL") == "true",
		},
	}
	return cfg, nil
}
