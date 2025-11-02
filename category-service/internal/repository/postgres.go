package repository

import (
	"context"
	"errors"
	"fmt"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/category-service/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) Create(ctx context.Context, category *models.Category) (int64, error) {
	query := `INSERT INTO categories (name) VALUES ($1) RETURNING id`
	var id int64
	err := r.pool.QueryRow(ctx, query, category.Name).Scan(&id)
	if err != nil {
		var pgErr *pgconn.PgError
		fmt.Printf("Error outside %v\n", err)
		if errors.As(err, &pgErr) {
			fmt.Printf("Error inside %v\n", pgErr)
			if pgErr.Code == "23505" {
				return 0, ErrDuplicateCategory
			}
		}
		return 0, err
	}
	return id, nil
}

func (r *PostgresRepository) GetAll(ctx context.Context) ([]models.Category, error) {
	query := `SELECT id, name FROM categories ORDER BY name ASC`
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("repository.GetAll categories query: %w", err)
	}
	defer rows.Close()

	categories, err := pgx.CollectRows(rows, pgx.RowToStructByName[models.Category])
	if err != nil {
		return nil, fmt.Errorf("repository.GetAll categories scan: %w", err)
	}
	return categories, nil
}

func (r *PostgresRepository) GetByID(ctx context.Context, id int64) (*models.Category, error) {
	query := `SELECT id, name FROM categories WHERE id = $1`

	rows, err := r.pool.Query(ctx, query, id)
	if err != nil {
		return nil, fmt.Errorf("repository.GetByID query: %w", err)
	}

	// pgx.CollectOneRow - удобный способ получить одну строку и автоматически обработать ошибку ErrNoRows
	category, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[models.Category])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCategoryNotFound // Возвращаем нашу кастомную ошибку
		}
		return nil, fmt.Errorf("repository.GetByID scan: %w", err)
	}

	return &category, nil
}

func (r *PostgresRepository) GetByIDs(ctx context.Context, ids []int64) ([]models.Category, error) {
	if len(ids) == 0 {
		return []models.Category{}, nil
	}

	query := `SELECT id, name FROM categories WHERE id = ANY($1) ORDER BY name ASC`

	rows, err := r.pool.Query(ctx, query, ids)
	if err != nil {
		return nil, fmt.Errorf("repository.GetByIDs query: %w", err)
	}
	defer rows.Close()

	categories, err := pgx.CollectRows(rows, pgx.RowToStructByName[models.Category])
	if err != nil {
		return nil, fmt.Errorf("repository.GetByIDs scan: %w", err)
	}

	return categories, nil
}
