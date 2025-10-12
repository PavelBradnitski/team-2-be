package models

import (
	"time"
)

// UserRole определяет тип для ролей пользователя.
type UserRole string

const (
	RoleAdmin      UserRole = "Администратор"
	RoleHR         UserRole = "HR-специалист"
	RoleManager    UserRole = "Менеджер"
	RoleSpecialist UserRole = "Специалист"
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
	FirstName    string     `json:"first_name"`
	LastName     string     `json:"last_name"`
	Email        string     `json:"email"`
	PasswordHash string     `json:"-"`
	Role         UserRole   `json:"role"`
	Status       UserStatus `json:"status"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}
