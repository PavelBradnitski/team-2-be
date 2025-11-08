package repository

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresRepository
type PostgresRepository struct {
	pool   *pgxpool.Pool
	logger *slog.Logger
}

// NewPostgresRepository
func NewPostgresRepository(pool *pgxpool.Pool, logger *slog.Logger) *PostgresRepository {
	return &PostgresRepository{
		pool:   pool,
		logger: logger,
	}
}

func (r *PostgresRepository) Create(ctx context.Context, doc *models.Document) (int64, error) {
	query := `INSERT INTO documents (title, author_id, category_id, visible_to, file_id, created_at)
              VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`
	r.logger.Debug("executing create query", slog.String("query", query), slog.Any("args", doc))
	var docID int64
	// Используем pool.QueryRow
	err := r.pool.QueryRow(ctx, query,
		doc.Title, doc.AuthorID, doc.CategoryID, doc.VisibleTo, doc.FileID, doc.CreatedAt,
	).Scan(&docID)
	if err != nil {
		return 0, fmt.Errorf("repository.Create: %w", err)
	}
	return docID, nil
}

func (r *PostgresRepository) GetWithFilters(ctx context.Context, params GetDocumentsParams) ([]models.Document, error) {
	baseQuery := `SELECT id, title, author_id, category_id, visible_to, file_id, created_at FROM documents`
	var conditions []string
	var args []interface{}
	argID := 1

	if params.Cursor > 0 {
		conditions = append(conditions, fmt.Sprintf("id > $%d", argID))
		args = append(args, params.Cursor)
		argID++
	}

	if params.SearchTerm != nil && *params.SearchTerm != "" {
		conditions = append(conditions, fmt.Sprintf("title ILIKE $%d", argID))
		args = append(args, "%"+*params.SearchTerm+"%")
		argID++
	}

	if params.CategoryID != nil {
		conditions = append(conditions, fmt.Sprintf("category_id = $%d", argID))
		args = append(args, *params.CategoryID) // Разыменовываем указатель
		argID++
	}

	if len(params.VisibleTo) > 0 {
		conditions = append(conditions, fmt.Sprintf("(cardinality(visible_to) = 0 OR visible_to && $%d)", argID))
		args = append(args, params.VisibleTo)
		argID++
	}

	if len(conditions) > 0 {
		baseQuery += " WHERE " + strings.Join(conditions, " AND ")
	}

	if params.Limit > 0 {
		baseQuery += " ORDER BY id ASC"
		// } else if params.SortBy != "" {
		// baseQuery += fmt.Sprintf(" ORDER BY %s %s", params.SortBy, params.SortOrder)
	} else {
		baseQuery += " ORDER BY created_at DESC"
	}

	if params.Limit > 0 {
		queryLimit := params.Limit + 1
		baseQuery += fmt.Sprintf(" LIMIT $%d", argID)
		args = append(args, queryLimit)
		argID++
	}

	r.logger.Debug("executing get with filters query", slog.String("query", baseQuery), slog.Any("args", args))

	rows, err := r.pool.Query(ctx, baseQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("repository.GetWithFilters query: %w", err)
	}
	defer rows.Close()

	documents, err := pgx.CollectRows(rows, pgx.RowToStructByName[models.Document])
	if err != nil {
		return nil, fmt.Errorf("repository.GetWithFilters scan: %w", err)
	}

	return documents, nil
}

func (r *PostgresRepository) GetByID(ctx context.Context, id int64) (*models.Document, error) {
	query := `SELECT id, title, author_id, category_id, visible_to, file_id, created_at
	          FROM documents WHERE id = $1`

	r.logger.Debug("executing get by id query", slog.String("query", query), slog.Int64("id", id))

	rows, err := r.pool.Query(ctx, query, id)
	if err != nil {
		return nil, fmt.Errorf("repository.GetByID query: %w", err)
	}

	doc, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[models.Document])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			r.logger.Debug("document not found by id", slog.Int64("id", id))
			return nil, ErrDocumentNotFound
		}
		return nil, fmt.Errorf("repository.GetByID scan: %w", err)
	}
	return &doc, nil
}

func (r *PostgresRepository) Update(ctx context.Context, doc *models.Document) error {
	query := `UPDATE documents SET title = $1, category_id = $2, visible_to = $3 WHERE id = $4`
	r.logger.Debug("executing update query", slog.String("query", query), slog.Int64("id", doc.ID))
	res, err := r.pool.Exec(ctx, query, doc.Title, doc.CategoryID, doc.VisibleTo, doc.ID)
	if err != nil {
		return fmt.Errorf("repository.Update: %w", err)
	}
	if res.RowsAffected() == 0 {
		r.logger.Debug("document not found for update", slog.Int64("id", doc.ID))
		return ErrDocumentNotFound
	}
	return nil
}

func (r *PostgresRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM documents WHERE id = $1`

	r.logger.Debug("executing delete query", slog.String("query", query), slog.Int64("id", id))

	res, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("repository.Delete: %w", err)
	}
	if res.RowsAffected() == 0 {
		r.logger.Debug("document not found for deletion", slog.Int64("id", id))
		return ErrDocumentNotFound
	}
	return nil
}
