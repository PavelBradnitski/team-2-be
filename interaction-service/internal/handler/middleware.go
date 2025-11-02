package handler

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/interaction-service/internal/contextkeys"
)

var errAuthHeaderMissing = errors.New("authorization header is missing")

// authMiddleware проверяет JWT токен и извлекает claims пользователя.
func (h *Handler) authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		err := h.validateAndSetClaims(c)
		if err != nil {
			// Для публичного API любая ошибка валидации - это 401
			c.AbortWithStatusJSON(http.StatusUnauthorized, ErrorResponse{Error: err.Error()})
			return
		}
		c.Next()
	}
}

func (h *Handler) optionalAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		err := h.validateAndSetClaims(c)

		// Мы реагируем на ошибку, только если она НЕ связана с отсутствием заголовка.
		// Если заголовок есть, но он плохой - это 401.
		// Если заголовка нет - это нормально, просто идем дальше.
		if err != nil && !errors.Is(err, errAuthHeaderMissing) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, ErrorResponse{Error: err.Error()})
			return
		}
		c.Next()
	}
}

func (h *Handler) validateAndSetClaims(c *gin.Context) error {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		// Возвращаем специальную ошибку, чтобы вызывающий мог решить, что делать.
		return errAuthHeaderMissing
	}

	headerParts := strings.Split(authHeader, " ")
	if len(headerParts) != 2 || headerParts[0] != "Bearer" {
		return fmt.Errorf("invalid Authorization header format")
	}
	tokenString := headerParts[1]

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(h.jwtSecret), nil
	})
	if err != nil {
		return fmt.Errorf("invalid token: %w", err)
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		userIDFloat, ok := claims["user_id"].(float64)
		if !ok {
			return fmt.Errorf("invalid token: user_id claim is missing or not a number")
		}
		c.Set("userID", int64(userIDFloat))
		if audClaim, ok := claims["aud"].([]interface{}); ok && len(audClaim) > 0 {
			if userRole, ok := audClaim[0].(string); ok {
				c.Set("userRole", userRole)
			}
		}
		parentCtx := c.Request.Context()
		ctxWithToken := context.WithValue(parentCtx, contextkeys.AuthTokenKey, authHeader)
		c.Request = c.Request.WithContext(ctxWithToken)

		return nil // Успех
	}

	return fmt.Errorf("invalid token")
}

func getAuthTokenFromCtx(c *gin.Context) (string, bool) {
	token, ok := c.Request.Context().Value(contextkeys.AuthTokenKey).(string)
	return token, ok
}
