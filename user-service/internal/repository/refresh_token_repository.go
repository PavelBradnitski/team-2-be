package repository

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/models"
)

// RefreshTokenRepository определяет контракт для работы с рефреш-токенами.
type RefreshTokenRepository interface {
	Create(ctx context.Context, token *models.RefreshToken) error
	FindByToken(ctx context.Context, token string) (*models.RefreshToken, error)
	Delete(ctx context.Context, id int64) error
}

type postgresRefreshTokenRepository struct {
	log *slog.Logger
	db  *pgxpool.Pool
}

func NewRefreshTokenRepository(log *slog.Logger, db *pgxpool.Pool) RefreshTokenRepository {
	return &postgresRefreshTokenRepository{log: log, db: db}
}

// hashToken хеширует токен перед сохранением/поиском в БД.
func hashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

func (r *postgresRefreshTokenRepository) Create(ctx context.Context, token *models.RefreshToken) error {
	sql := `INSERT INTO refresh_tokens (user_id, token_hash, expires_at) VALUES ($1, $2, $3) RETURNING id`

	err := r.db.QueryRow(ctx, sql, token.UserID, token.TokenHash, token.ExpiresAt).Scan(&token.ID)
	if err != nil {
		r.log.Error("Ошибка создания рефреш-токена в БД", slog.Any("error", err))
		return fmt.Errorf("ошибка создания рефреш-токена: %w", err)
	}
	return nil
}

func (r *postgresRefreshTokenRepository) FindByToken(ctx context.Context, token string) (*models.RefreshToken, error) {
	tokenHash := hashToken(token)
	sql := `SELECT id, user_id, token_hash, expires_at FROM refresh_tokens WHERE token_hash = $1`

	var rt models.RefreshToken
	err := r.db.QueryRow(ctx, sql, tokenHash).Scan(&rt.ID, &rt.UserID, &rt.TokenHash, &rt.ExpiresAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		r.log.Error("Ошибка поиска рефреш-токена", slog.Any("error", err))
		return nil, fmt.Errorf("ошибка поиска рефреш-токена: %w", err)
	}
	return &rt, nil
}

func (r *postgresRefreshTokenRepository) Delete(ctx context.Context, id int64) error {
	sql := `DELETE FROM refresh_tokens WHERE id = $1`

	cmdTag, err := r.db.Exec(ctx, sql, id)
	if err != nil {
		r.log.Error("Ошибка удаления рефреш-токена", slog.Int64("id", id), slog.Any("error", err))
		return fmt.Errorf("ошибка удаления рефреш-токена: %w", err)
	}
	if cmdTag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
