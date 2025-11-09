package repository

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrProfileNotFound = errors.New("profile not found")

type ProfileRepository interface {
	Create(ctx context.Context, profile *models.Profile) (int64, error)
	GetByID(ctx context.Context, id int64) (*models.Profile, error)
	GetByIDs(ctx context.Context, ids []int64) ([]*models.Profile, error)
	GetByUserID(ctx context.Context, userID int64) (*models.Profile, error)
	UpdateNames(ctx context.Context, id int64, firstName, lastName string) error
	UpdateAvatar(ctx context.Context, id int64, avatarURL *string) error
	SearchByNames(ctx context.Context, query string) ([]int64, error)
	DeleteByID(ctx context.Context, profileID int64) error
}

type PostgresProfileRepository struct {
	pool   *pgxpool.Pool
	logger *slog.Logger
}

func NewPostgresProfileRepository(pool *pgxpool.Pool, logger *slog.Logger) *PostgresProfileRepository {
	return &PostgresProfileRepository{
		pool:   pool,
		logger: logger,
	}
}

func (r *PostgresProfileRepository) Create(ctx context.Context, profile *models.Profile) (int64, error) {
	const query = `
		INSERT INTO profiles (first_name, last_name, avatar_url)
		VALUES ($1, $2, $3) RETURNING id`

	var id int64
	if err := r.pool.QueryRow(ctx, query, profile.FirstName, profile.LastName, profile.AvatarURL).Scan(&id); err != nil {
		return 0, fmt.Errorf("create profile: %w", err)
	}
	return id, nil
}

func (r *PostgresProfileRepository) GetByID(ctx context.Context, id int64) (*models.Profile, error) {
	const query = `
		SELECT id, first_name, last_name, avatar_url, created_at, updated_at
		FROM profiles WHERE id = $1`

	rows, err := r.pool.Query(ctx, query, id)
	if err != nil {
		return nil, fmt.Errorf("get profile by id: %w", err)
	}
	defer rows.Close()

	profile, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[models.Profile])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProfileNotFound
		}
		return nil, fmt.Errorf("scan profile by id: %w", err)
	}
	return &profile, nil
}

func (r *PostgresProfileRepository) GetByIDs(ctx context.Context, ids []int64) ([]*models.Profile, error) {
	if len(ids) == 0 {
		return []*models.Profile{}, nil
	}

	const query = `
		SELECT id, first_name, last_name, avatar_url, created_at, updated_at
		FROM profiles
		WHERE id = ANY($1)`

	rows, err := r.pool.Query(ctx, query, ids)
	if err != nil {
		return nil, fmt.Errorf("get profiles by ids: %w", err)
	}
	defer rows.Close()

	rawProfiles, err := pgx.CollectRows(rows, pgx.RowToStructByName[models.Profile])
	if err != nil {
		return nil, fmt.Errorf("scan profiles by ids: %w", err)
	}

	profiles := make([]*models.Profile, len(rawProfiles))
	for i := range rawProfiles {
		profile := rawProfiles[i]
		profiles[i] = &profile
	}
	return profiles, nil
}

func (r *PostgresProfileRepository) GetByUserID(ctx context.Context, userID int64) (*models.Profile, error) {
	// SQL-запрос, который связывает таблицы users и profiles
	query := `
		SELECT
			p.id,
			p.first_name,
			p.last_name,
			p.avatar_url,
			p.created_at,
			p.updated_at
		FROM
			profiles p
		JOIN
			users u ON p.id = u.profile_id
		WHERE
			u.id = $1`

	var profile models.Profile

	// Выполняем запрос
	err := r.pool.QueryRow(ctx, query, userID).Scan(
		&profile.ID,
		&profile.FirstName,
		&profile.LastName,
		&profile.AvatarURL,
		&profile.CreatedAt,
		&profile.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProfileNotFound
		}
		return nil, err
	}

	return &profile, nil
}

func (r *PostgresProfileRepository) SearchByNames(ctx context.Context, query string) ([]int64, error) {
	sqlQuery := `
		SELECT id FROM profiles
		WHERE 
			first_name ILIKE $1 OR
			last_name ILIKE $1 OR
			CONCAT(first_name, ' ', last_name) ILIKE $1
		LIMIT 100`

	searchPattern := "%" + query + "%"

	rows, err := r.pool.Query(ctx, sqlQuery, searchPattern)
	if err != nil {
		return nil, fmt.Errorf("ошибка выполнения поискового запроса: %w", err)
	}
	defer rows.Close()

	var profileIDs []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("ошибка сканирования ID профиля: %w", err)
		}
		profileIDs = append(profileIDs, id)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ошибка при итерации результатов поиска: %w", err)
	}

	return profileIDs, nil
}

func (r *PostgresProfileRepository) UpdateNames(ctx context.Context, id int64, firstName, lastName string) error {
	const query = `
		UPDATE profiles
		SET first_name = $1, last_name = $2, updated_at = NOW()
		WHERE id = $3`

	result, err := r.pool.Exec(ctx, query, firstName, lastName, id)
	if err != nil {
		return fmt.Errorf("update profile names: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrProfileNotFound
	}
	return nil
}

func (r *PostgresProfileRepository) UpdateAvatar(ctx context.Context, id int64, avatarURL *string) error {
	const query = `
		UPDATE profiles
		SET avatar_url = $1, updated_at = NOW()
		WHERE id = $2`

	result, err := r.pool.Exec(ctx, query, avatarURL, id)
	if err != nil {
		return fmt.Errorf("update profile avatar: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrProfileNotFound
	}
	return nil
}

// DeleteByID удаляет профиль из базы данных по его первичному ключу.
func (r *PostgresProfileRepository) DeleteByID(ctx context.Context, profileID int64) error {
	const op = "repository.DeleteByID"

	query := "DELETE FROM profiles WHERE id = $1"

	ct, err := r.pool.Exec(ctx, query, profileID)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if ct.RowsAffected() == 0 {
		return ErrProfileNotFound
	}

	return nil
}
