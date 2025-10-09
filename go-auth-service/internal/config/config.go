package config

import "fmt"

type PostgresConfig struct {
	User     string
	Password string
	Host     string
	Port     string
	DBName   string
}

// DSN (Data Source Name) возвращает строку подключения к базе данных
func (cfg *PostgresConfig) DSN() string {
	// postgres://user:password@host:port/dbname?sslmode=disable
	// ВАЖНО: sslmode=disable используется для простоты. В production используйте sslmode=require.
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.DBName)
}
