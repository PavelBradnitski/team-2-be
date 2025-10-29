package models

import "github.com/golang-jwt/jwt/v5"

// Пользователь
type User struct {
	ID        string  `json:"id"`
	FirstName string  `json:"first_name"`
	LastName  string  `json:"last_name"`
	AvatarURL *string `json:"avatar_url,omitempty"`
}

type JWTClaims struct {
	jwt.RegisteredClaims
	UserID int64 `json:"user_id"`
}

// Структура для запроса на обновление профиля
type UpdateProfileRequest struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

// Структура для запроса на создание профиля
type CreateProfileRequest struct {
	ID        string `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}
