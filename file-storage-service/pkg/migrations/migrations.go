package migrations

import (
	"errors"
	"fmt"
	"log/slog"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/pkg/config"
)

func Apply(log *slog.Logger, dbConfig config.PostgresConfig) error {
	dbUrl := fmt.Sprintf("pgx5://%s:%s@%s:%s/%s?sslmode=disable&x-migrations-table=file_storage_schema_migrations",
		dbConfig.User, dbConfig.Password, dbConfig.Host, dbConfig.Port, dbConfig.DBName)

	m, err := migrate.New("file://migrations", dbUrl)
	if err != nil {
		return fmt.Errorf("не удалось создать экземпляр миграции: %w", err)
	}

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("не удалось применить миграции: %w", err)
	} else if errors.Is(err, migrate.ErrNoChange) {
		log.Info("Изменений в базе данных нет, миграции актуальны.")
	} else {
		log.Info("Миграции успешно применены.")
	}

	return nil
}
