package api

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/models"

	"github.com/golang-jwt/jwt/v5"
)

// Ключ для хранения данных пользователя
type AuthContextKey string

const UserIDKey AuthContextKey = "userID"
const UserRoleKey AuthContextKey = "userRole"

// Проверяет JWT токен из Authorization
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Unauthorized: отсутствует заголовок Authorization", http.StatusUnauthorized)
			return
		}

		headerParts := strings.Split(authHeader, " ")
		if len(headerParts) != 2 || strings.ToLower(headerParts[0]) != "bearer" {
			http.Error(w, "Unauthorized: неверный формат заголовка Authorization", http.StatusUnauthorized)
			return
		}

		tokenString := headerParts[1]
		claims := &models.JWTClaims{} // Используем нашу новую правильную структуру

		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			jwtSecret := os.Getenv("JWT_SECRET_KEY")
			return []byte(jwtSecret), nil
		})

		if err != nil || !token.Valid {
			log.Printf("Ошибка валидации токена: %v", err)
			http.Error(w, "Unauthorized: невалидный токен", http.StatusUnauthorized)
			return
		}

		// --- ИЗВЛЕКАЕМ РОЛЬ ИЗ ПОЛЯ AUDIENCE ---
		var userRole string
		// claims.Audience будет иметь тип []string благодаря RegisteredClaims
		if len(claims.Audience) > 0 {
			// Берем первую роль из списка, как в старом коде
			userRole = claims.Audience[0]
		} else {
			log.Printf("Токен для пользователя %d не содержит роли в поле 'aud'", claims.UserID)
			http.Error(w, "Unauthorized: не удалось определить роль пользователя", http.StatusUnauthorized)
			return
		}

		// Сохраняем ID и роль в контекст
		ctx := context.WithValue(r.Context(), UserIDKey, claims.UserID)
		ctx = context.WithValue(ctx, UserRoleKey, userRole)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// Проверяет, имеет ли пользователь доступ к профилю
func ProfileAccessMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Получаем ID из URL (это всегда строка)
		requestedUserIDStr := r.PathValue("userId")

		// Конвертируем строку из URL в int64 для сравнения
		requestedUserID, err := strconv.ParseInt(requestedUserIDStr, 10, 64)
		if err != nil {
			// Если в URL не число, это некорректный запрос
			http.Error(w, "Bad Request: ID пользователя должен быть числом", http.StatusBadRequest)
			return
		}

		// Получаем ID аутентифицированного пользователя из контекста (теперь это int64)
		authUserID, ok := r.Context().Value(UserIDKey).(int64)
		if !ok {
			http.Error(w, "Internal Server Error: не удалось получить ID пользователя из контекста", http.StatusInternalServerError)
			return
		}

		// Пользователь может получить или изменить только свой собственный профиль
		if requestedUserID != authUserID {
			log.Printf("Доступ запрещен: пользователь %d пытается получить доступ к профилю %d", authUserID, requestedUserID)
			http.Error(w, "Forbidden: у вас нет прав на доступ к этому профилю", http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// Проверка на соответствие роли
func RoleMiddleware(allowedRoles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Получаем роль пользователя из контекста, которую туда положил AuthMiddleware
			userRole, ok := r.Context().Value(UserRoleKey).(string)
			if !ok {
				http.Error(w, "Internal Server Error: не удалось получить роль пользователя из контекста", http.StatusInternalServerError)
				return
			}

			// Проверяем, есть ли роль пользователя в списке разрешенных
			for _, role := range allowedRoles {
				if userRole == role {
					// Роль подходит, передаем управление дальше
					next.ServeHTTP(w, r)
					return
				}
			}

			// Если цикл завершился, а роль не найдена - доступ запрещен
			log.Printf("Доступ запрещен для роли '%s'", userRole)
			http.Error(w, "Forbidden: у вас недостаточно прав для выполнения этого действия", http.StatusForbidden)
		})
	}
}
