package storage

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/go-auth-service/internal/models"
)

// UserStore - интерфейс для работы с пользователями
type UserStore interface {
	GetUserByEmail(ctx context.Context, email string) (*models.AuthUser, error)
	StorePasswordSetupToken(ctx context.Context, token string, userID uuid.UUID, expiresAt time.Time) error
	CreateUser(ctx context.Context, user models.AuthUser) (*models.AuthUser, error)
}
