package api

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/models"
)

// AuthContextKey - кастомный тип для ключей контекста.
type AuthContextKey string

const UserIDKey AuthContextKey = "userID"
const UserRoleKey AuthContextKey = "userRole"

// AuthMiddleware - проверяет JWT и извлекает user_id (int64) и роль (из audience).
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			RespondWithError(w, http.StatusUnauthorized, "Unauthorized: отсутствует заголовок Authorization")
			return
		}

		headerParts := strings.Split(authHeader, " ")
		if len(headerParts) != 2 || strings.ToLower(headerParts[0]) != "bearer" {
			RespondWithError(w, http.StatusUnauthorized, "Unauthorized: неверный формат заголовка Authorization")
			return
		}

		tokenString := headerParts[1]
		claims := &models.JWTClaims{}

		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			jwtSecret := os.Getenv("JWT_SECRET_KEY")
			return []byte(jwtSecret), nil
		})

		if err != nil || !token.Valid {
			log.Printf("Ошибка валидации токена: %v", err)
			RespondWithError(w, http.StatusUnauthorized, "Unauthorized: невалидный токен")
			return
		}

		// Извлекаем роль из поля Audience.
		var userRole string
		if len(claims.Audience) > 0 {
			userRole = claims.Audience[0]
		} else {
			log.Printf("Токен для пользователя %d не содержит роли в поле 'aud'", claims.UserID)
			RespondWithError(w, http.StatusUnauthorized, "Unauthorized: не удалось определить роль пользователя")
			return
		}

		// Сохраняем ID (int64) и роль в контекст.
		ctx := context.WithValue(r.Context(), UserIDKey, claims.UserID)
		ctx = context.WithValue(ctx, UserRoleKey, userRole)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// ProfileAccessMiddleware - проверяет, что ID из токена (int64) совпадает с ID в URL.
func ProfileAccessMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestedUserIDStr := r.PathValue("userId")
		requestedUserID, err := strconv.ParseInt(requestedUserIDStr, 10, 64)
		if err != nil {
			RespondWithError(w, http.StatusBadRequest, "Bad Request: ID пользователя должен быть числом")
			return
		}

		authUserID, ok := r.Context().Value(UserIDKey).(int64)
		if !ok {
			RespondWithError(w, http.StatusInternalServerError, "Internal Server Error: не удалось получить ID пользователя из контекста")
			return
		}

		if requestedUserID != authUserID {
			log.Printf("Доступ запрещен: пользователь %d пытается получить доступ к профилю %d", authUserID, requestedUserID)
			RespondWithError(w, http.StatusForbidden, "Forbidden: у вас нет прав на доступ к этому профилю")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// RoleMiddleware - проверяет, входит ли роль пользователя в список разрешенных.
func RoleMiddleware(allowedRoles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userRole, ok := r.Context().Value(UserRoleKey).(string)
			if !ok {
				RespondWithError(w, http.StatusInternalServerError, "Internal Server Error: не удалось получить роль пользователя из контекста")
				return
			}

			for _, role := range allowedRoles {
				if userRole == role {
					next.ServeHTTP(w, r)
					return
				}
			}

			log.Printf("Доступ запрещен для роли '%s'", userRole)
			RespondWithError(w, http.StatusForbidden, "Forbidden: у вас недостаточно прав для выполнения этого действия")
		})
	}
}
