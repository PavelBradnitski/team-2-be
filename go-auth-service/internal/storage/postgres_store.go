// internal/storage/postgres_store.go
package storage

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx"
	"github.com/jackc/pgx/v5/pgxpool"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/go-auth-service/internal/models"
)

type PostgresUserStore struct {
	db *pgxpool.Pool
}

func NewPostgresUserStore(db *pgxpool.Pool) *PostgresUserStore {
	return &PostgresUserStore{db: db}
}

func (s *PostgresUserStore) GetUserByEmail(ctx context.Context, email string) (*models.AuthUser, error) {
	query := `SELECT id, email, password_hash, role FROM users WHERE email = $1`

	user := &models.AuthUser{}

	err := s.db.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.Role,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("пользователь не найден")
		}
		return nil, err
	}

	return user, nil
}

func (s *PostgresUserStore) StorePasswordSetupToken(ctx context.Context, token string, userID uuid.UUID, expiresAt time.Time) error {
	query := `INSERT INTO password_setup_tokens (token, user_id, expires_at) VALUES ($1, $2, $3)`
	_, err := s.db.Exec(ctx, query, token, userID, expiresAt)
	return err
}

// CreateUser
func (s *PostgresUserStore) CreateUser(ctx context.Context, user models.AuthUser) (*models.AuthUser, error) {
	query := `
		INSERT INTO users (email, password_hash, role)
		VALUES ($1, '', $2)
		RETURNING id`

	var userID uuid.UUID
	err := s.db.QueryRow(ctx, query, user.Email, user.Role).Scan(&userID)
	if err != nil {
		return nil, err
	}

	user.ID = userID
	return &user, nil
}
