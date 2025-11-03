package handler

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/internal/contextkeys"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/internal/dto"
)

func (h *FileHandler) authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		const op = "handler.authMiddleware"

		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			h.log.Warn("отсутствует заголовок Authorization", slog.String("op", op))
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "Authorization header is missing"})
			return
		}

		headerParts := strings.Split(authHeader, " ")
		if len(headerParts) != 2 || headerParts[0] != "Bearer" {
			h.log.Warn("неверный формат заголовка Authorization", slog.String("op", op))
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "Invalid Authorization header format"})
			return
		}

		tokenString := headerParts[1]
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return []byte(h.jwtSecret), nil
		})

		if err != nil {
			h.log.Warn("невалидный токен", slog.String("op", op), slog.Any("error", err))
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "Invalid token"})
			return
		}

		if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
			// Извлекаем ID пользователя
			userIDFloat, ok := claims["user_id"].(float64)
			if !ok {
				h.log.Warn("не удалось извлечь user_id из токена", slog.String("op", op))
				c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "Invalid token claims"})
				return
			}
			userID := int64(userIDFloat)

			// Извлекаем роль пользователя
			audClaim, ok := claims["aud"].([]interface{})
			if !ok || len(audClaim) == 0 {
				h.log.Warn("не удалось извлечь aud (роль) из токена", slog.String("op", op))
				c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "Invalid token claims"})
				return
			}
			userRole := audClaim[0].(string)

			// Обогащаем контекст запроса
			ctxWithUser := context.WithValue(c.Request.Context(), contextkeys.UserIDKey, userID)
			ctxWithRole := context.WithValue(ctxWithUser, contextkeys.UserRoleKey, userRole)
			c.Request = c.Request.WithContext(ctxWithRole)

			h.log.Info("пользователь успешно аутентифицирован", slog.Int64("userID", userID), slog.String("userRole", userRole))
			c.Next()
		} else {
			h.log.Warn("невалидные claims или токен не прошел проверку", slog.String("op", op))
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "Invalid token"})
		}
	}
}
