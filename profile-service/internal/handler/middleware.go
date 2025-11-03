package handler

import (
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-1-auth-definitions/roles"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/internal/dto"
)

func (h *Handler) loggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		requestID := uuid.NewString()

		requestLogger := h.logger.With(
			slog.String("request_id", requestID),
			slog.String("method", c.Request.Method),
			slog.String("path", c.Request.URL.Path),
		)

		c.Set("logger", requestLogger)
		c.Next()

		requestLogger.Info("request completed",
			slog.Int("status", c.Writer.Status()),
			slog.Duration("latency", time.Since(start)),
		)
	}
}

func (h *Handler) authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "authorization header missing"})
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "invalid authorization header"})
			return
		}

		tokenString := parts[1]
		claims := jwt.MapClaims{}
		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(h.jwtSecret), nil
		})
		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "invalid token"})
			return
		}

		userID, err := extractUserID(claims)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "invalid user_id claim"})
			return
		}

		role, err := extractRole(claims)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "invalid role claim"})
			return
		}

		c.Set("userID", userID)
		c.Set("userRole", role)
		c.Next()
	}
}

func (h *Handler) requireRole(allowed ...roles.Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, ok := c.Get("userRole")
		if !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, dto.ErrorResponse{Error: "role not found in token"})
			return
		}
		roleStr, _ := role.(string)
		for _, allowedRole := range allowed {
			if roleStr == string(allowedRole) {
				c.Next()
				return
			}
		}
		c.AbortWithStatusJSON(http.StatusForbidden, dto.ErrorResponse{Error: "insufficient permissions"})
	}
}

func (h *Handler) requireProfileOwner() gin.HandlerFunc {
	return func(c *gin.Context) {
		authUserID, ok := c.Get("userID")
		if !ok {
			c.AbortWithStatusJSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "user id missing in context"})
			return
		}
		authID, ok := authUserID.(int64)
		if !ok {
			c.AbortWithStatusJSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "invalid user id type"})
			return
		}

		pathIDStr := c.Param("userId")
		pathID, err := strconv.ParseInt(pathIDStr, 10, 64)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, dto.ErrorResponse{Error: "userId must be numeric"})
			return
		}

		if pathID != authID {
			c.AbortWithStatusJSON(http.StatusForbidden, dto.ErrorResponse{Error: "you cannot access another user's profile"})
			return
		}

		c.Set("userID", pathID)
		c.Next()
	}
}

func extractUserID(claims jwt.MapClaims) (int64, error) {
	switch v := claims["user_id"].(type) {
	case float64:
		return int64(v), nil
	case string:
		return strconv.ParseInt(v, 10, 64)
	}
	if sub, ok := claims["sub"].(string); ok {
		return strconv.ParseInt(sub, 10, 64)
	}
	return 0, jwt.ErrTokenInvalidClaims
}

func extractRole(claims jwt.MapClaims) (string, error) {
	if role, ok := claims["role"].(string); ok && role != "" {
		return role, nil
	}
	if aud, ok := claims["aud"]; ok {
		switch v := aud.(type) {
		case []interface{}:
			for _, item := range v {
				if role, ok := item.(string); ok && role != "" {
					return role, nil
				}
			}
		case string:
			if v != "" {
				return v, nil
			}
		}
	}
	return "", jwt.ErrTokenInvalidClaims
}
