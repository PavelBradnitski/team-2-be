package models

import (
	"time"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-1-auth-definitions/roles"
)

// UserStatus определяет статус аккаунта пользователя.
type UserStatus string

const (
	StatusPendingConfirmation UserStatus = "PendingConfirmation"
	StatusConfirmed           UserStatus = "Confirmed"
)

// User представляет модель пользователя в системе.
type User struct {
	ID           int64      `json:"id"`
	ProfileId    int64      `json:"profile_id"`
	Email        string     `json:"email"`
	PasswordHash string     `json:"-"`
	Role         roles.Role `json:"role"`
	Status       UserStatus `json:"status"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	FirstName    string     `json:"-"`
	LastName     string     `json:"-"`
	AvatarURL    *string    `json:"-"`
}
