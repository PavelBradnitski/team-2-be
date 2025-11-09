package config

import (
	"fmt"
	"time"

	"github.com/caarlos0/env/v10"
	"github.com/joho/godotenv"
)

// PostgresConfig хранит параметры для подключения к базе данных PostgreSQL.
type PostgresConfig struct {
	User     string `env:"DB_USER,required"`
	Password string `env:"DB_PASSWORD,required"`
	Host     string `env:"DB_HOST,required"`
	Port     string `env:"DB_PORT,required"`
	DBName   string `env:"DB_NAME,required"`
}

// SMTPConfig хранит параметры для подключения к SMTP-серверу (MailHog).
type SMTPConfig struct {
	Host   string `env:"SMTP_HOST,required"`
	Port   string `env:"SMTP_PORT,required"`
	Sender string `env:"SMTP_SENDER,required"`
}

// AppConfig хранит общие параметры приложения.
type AppConfig struct {
	ProfileServiceURL   string        `env:"PROFILE_SERVICE_URL,required"`
	JWTSecret           string        `env:"JWT_SECRET,required"`
	FrontendURL         string        `env:"FRONTEND_URL,required"`
	Env                 string        // определяем prod или dev для логгера
	AccessTokenTTL      time.Duration `env:"ACCESS_TOKEN_TTL" envDefault:"15m"`
	RefreshTokenTTL     time.Duration `env:"REFRESH_TOKEN_TTL" envDefault:"720h"`
	SetPasswordTokenTTL time.Duration `env:"SET_PASSWORD_TOKEN_TTL" envDefault:"24h"`
}

// Config - это общая структура конфигурации для всего приложения.
type Config struct {
	ServerPort string `env:"USER_SERVICE_PORT,required"`

	DB   PostgresConfig
	SMTP SMTPConfig
	App  AppConfig
}

// Load загружает конфигурацию из .env файла и переменных окружения.
func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{}

	if err := env.Parse(cfg); err != nil {
		return nil, fmt.Errorf("ошибка парсинга конфигурации: %w", err)
	}

	return cfg, nil
}
