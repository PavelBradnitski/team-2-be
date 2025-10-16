package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx"
	"github.com/jackc/pgx/v5/pgxpool"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/internal/config"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/internal/models"
)

// PostgresFileRepository реализует интерфейс FileRepository для PostgreSQL.
type PostgresFileRepository struct {
	db *pgxpool.Pool
}

// NewPostgresFileRepository создает новый экземпляр репозитория.
func NewPostgresFileRepository(pool *pgxpool.Pool) *PostgresFileRepository {
	return &PostgresFileRepository{db: pool}
}

// NewDBPool создает и возвращает новый пул соединений к базе данных.
func NewDBPool(cfg config.PostgresConfig) (*pgxpool.Pool, error) {
	connString := fmt.Sprintf("postgres://%s:%s@%s:%s/%s", cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.DBName)
	pool, err := pgxpool.New(context.Background(), connString)
	if err != nil {
		return nil, fmt.Errorf("не удалось создать пул соединений: %w", err)
	}
	return pool, nil
}

// Save сохраняет метаданные файла в базу данных.
func (r *PostgresFileRepository) Save(ctx context.Context, file *models.File) error {
	// ИЗМЕНЕНО: Возвращаем file_path в запрос
	query := `INSERT INTO files (id, original_name, stored_name, file_path, mime_type, size_bytes, created_at)
              VALUES ($1, $2, $3, $4, $5, $6, $7)`
	// ИЗМЕНЕНО: Добавляем file.StoredName в качестве седьмого аргумента для file_path
	_, err := r.db.Exec(ctx, query, file.ID, file.OriginalName, file.StoredName, file.StoredName, file.MIMEType, file.SizeBytes, file.CreatedAt)
	if err != nil {
		return fmt.Errorf("ошибка при сохранении файла в БД: %w", err)
	}
	return nil
}

// FindByID находит метаданные файла по его ID.
func (r *PostgresFileRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.File, error) {
	// ИЗМЕНЕНО: Убеждаемся, что читаем file_path, так как он есть в таблице
	query := `SELECT id, original_name, stored_name, file_path, mime_type, size_bytes, created_at FROM files WHERE id = $1`
	row := r.db.QueryRow(ctx, query, id)

	var file models.File
	// ИЗМЕНЕНО: Добавляем &file.FilePath в Scan, чтобы соответствовать запросу
	err := row.Scan(&file.ID, &file.OriginalName, &file.StoredName, &file.FilePath, &file.MIMEType, &file.SizeBytes, &file.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("файл с ID %s не найден", id)
		}
		return nil, fmt.Errorf("ошибка при поиске файла в БД: %w", err)
	}
	return &file, nil
}

// DeleteByID удаляет метаданные файла из базы данных по его ID.
func (r *PostgresFileRepository) DeleteByID(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM files WHERE id = $1`
	cmdTag, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("ошибка при удалении файла из БД: %w", err)
	}
	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf("файл с ID %s не найден для удаления", id)
	}
	return nil
}
