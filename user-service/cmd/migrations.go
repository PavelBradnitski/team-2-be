package main

import (
	"errors"
	"fmt"
	"log"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/pkg/config"
)

// runMigrations выполняет миграции базы данных.
func runMigrations(dbConfig config.PostgresConfig) error {
	dbUrl := fmt.Sprintf("pgx5://%s:%s@%s:%s/%s?sslmode=disable&x-migrations-table=user_schema_migrations",
		dbConfig.User, dbConfig.Password, dbConfig.Host, dbConfig.Port, dbConfig.DBName)

	m, err := migrate.New("file://migrations", dbUrl)
	if err != nil {
		return fmt.Errorf("не удалось создать экземпляр миграции: %w", err)
	}

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("не удалось применить миграции: %w", err)
	} else if errors.Is(err, migrate.ErrNoChange) {
		log.Println("Изменений в базе данных нет, миграции актуальны.")
	} else {
		log.Println("Миграции успешно применены.")
	}
	return nil
}
