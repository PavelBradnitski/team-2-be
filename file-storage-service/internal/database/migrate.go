package database

import (
	"errors"
	"fmt"
	"log"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/internal/config"
)

// RunMigrations выполняет миграции базы данных.
func RunMigrations(cfg config.PostgresConfig, migrationsPath string) {
	// &x-migrations-table=... задает имя таблицы для хранения истории миграций.
	dsn := fmt.Sprintf("pgx5://%s:%s@%s:%s/%s?sslmode=disable&x-migrations-table=document_schema_migrations",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.DBName)

	sourceURL := fmt.Sprintf("file://%s", migrationsPath)

	m, err := migrate.New(sourceURL, dsn)
	if err != nil {
		log.Fatalf("Ошибка при инициализации миграций: %v", err)
	}

	if err := m.Up(); err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			log.Println("Миграции не требуются. База данных в актуальном состоянии.")
		} else {
			log.Fatalf("Ошибка при применении миграций: %v", err)
		}
	} else {
		log.Println("Миграции успешно применены.")
	}
}
