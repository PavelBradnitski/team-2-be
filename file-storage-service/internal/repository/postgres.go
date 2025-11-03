package repository

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/internal/models"
)

const (
	saveOp       = "repository.Save"
	findByIdOp   = "repository.FindByID"
	deleteByIdOp = "repository.DeleteByID"
)

// PostgresFileRepository реализует интерфейс FileRepository для PostgreSQL.
type PostgresFileRepository struct {
	log *slog.Logger
	db  *pgxpool.Pool
}

// NewPostgresFileRepository создает новый экземпляр репозитория.
func NewPostgresFileRepository(log *slog.Logger, pool *pgxpool.Pool) *PostgresFileRepository {
	return &PostgresFileRepository{
		log: log,
		db:  pool,
	}
}

// Save сохраняет метаданные файла в базу данных.
func (r *PostgresFileRepository) Save(ctx context.Context, file *models.File) error {
	query := `INSERT INTO files (id, original_name, stored_name, file_path, mime_type, size_bytes, created_at)
              VALUES ($1, $2, $3, $4, $5, $6, $7)`
	_, err := r.db.Exec(ctx, query, file.ID, file.OriginalName, file.StoredName, file.StoredName, file.MIMEType, file.SizeBytes, file.CreatedAt)
	if err != nil {
		r.log.Error("ошибка выполнения INSERT-запроса", slog.String("op", saveOp), slog.Any("error", err))
		return fmt.Errorf("%s: %w", saveOp, err)
	}
	return nil
}

// FindByID находит метаданные файла по его ID.
func (r *PostgresFileRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.File, error) {
	query := `SELECT id, original_name, stored_name, file_path, mime_type, size_bytes, created_at FROM files WHERE id = $1`
	row := r.db.QueryRow(ctx, query, id)

	var file models.File
	err := row.Scan(&file.ID, &file.OriginalName, &file.StoredName, &file.FilePath, &file.MIMEType, &file.SizeBytes, &file.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, pgx.ErrNoRows
		}
		r.log.Error("ошибка сканирования результата SELECT-запроса", slog.String("op", findByIdOp), slog.String("id", id.String()), slog.Any("error", err))
		return nil, fmt.Errorf("%s: %w", findByIdOp, err)
	}
	return &file, nil
}

// DeleteByID удаляет метаданные файла из базы данных по его ID.
func (r *PostgresFileRepository) DeleteByID(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM files WHERE id = $1`
	cmdTag, err := r.db.Exec(ctx, query, id)
	if err != nil {
		r.log.Error("ошибка выполнения DELETE-запроса", slog.String("op", deleteByIdOp), slog.String("id", id.String()), slog.Any("error", err))
		return fmt.Errorf("%s: %w", deleteByIdOp, err)
	}
	if cmdTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}
