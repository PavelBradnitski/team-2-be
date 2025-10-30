package models

import "github.com/golang-jwt/jwt/v5"

// User - основная модель профиля пользователя.
type User struct {
	ID        int64   `json:"id"`
	FirstName string  `json:"first_name"`
	LastName  string  `json:"last_name"`
	AvatarURL *string `json:"avatar_url,omitempty"`
}

// JWTClaims - структура заявок в токене (от коллеги).
type JWTClaims struct {
	jwt.RegisteredClaims
	UserID int64 `json:"user_id"`
}

// UpdateProfileRequest - структура для запроса на обновление профиля.
type UpdateProfileRequest struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

// CreateProfileRequest - структура для запроса на создание профиля.
type CreateProfileRequest struct {
	ID        int64  `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}
