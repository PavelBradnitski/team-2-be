package handler

import (
	"time"
)

// CreateUserRequest определяет структуру JSON-тела для создания пользователя.
type CreateUserRequest struct {
	FirstName string `json:"first_name" binding:"required"`
	LastName  string `json:"last_name" binding:"required"`
	Email     string `json:"email" binding:"required"`
	Role      string `json:"role" binding:"required"`
}

// UserResponse определяет структуру JSON-ответа для одного пользователя.
type UserResponse struct {
	ID        int64     `json:"id"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	AvatarURL *string   `json:"avatar_url"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

// UpdateUserRoleRequest определяет тело запроса для смены роли.
type UpdateUserRoleRequest struct {
	Role string `json:"role" binding:"required"`
}

// ListUsersResponse определяет структуру ответа для списка пользователей с пагинацией.
type ListUsersResponse struct {
	Data       []UserResponse `json:"data"`
	NextCursor int64          `json:"next_cursor"` // ID последнего элемента, или 0 если это конец
	HasMore    bool           `json:"has_more"`
}

type BatchGetProfilesRequest struct {
	UserIDs []int64 `json:"user_ids" binding:"required"`
}

type BatchGetProfilesResponse struct {
	Profiles map[string]int64 `json:"profiles"`
}
