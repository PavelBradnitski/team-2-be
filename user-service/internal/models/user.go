package models

import (
	"time"

	"gitlab.ihub-2pmgames.by/brodnitski.pavel/auth-definitions/roles"
)

// UserStatus определяет статус аккаунта пользователя.
type UserStatus string

const (
	StatusPendingConfirmation UserStatus = "PendingConfirmation"
	StatusConfirmed           UserStatus = "Confirmed"
)

// User представляет модель пользователя в системе.
type User struct {
	ID        int64 `json:"id"`
	ProfileId int64 `json:"profile-id"`
	// FirstName    string     `json:"first_name"`
	// LastName     string     `json:"last_name"`
	Email        string     `json:"email"`
	PasswordHash string     `json:"-"`
	Role         roles.Role `json:"role"`
	Status       UserStatus `json:"status"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}
