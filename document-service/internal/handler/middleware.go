package handler

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-1-auth-definitions/roles"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/contextkeys"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/dto"
)

func (h *Handler) authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "Authorization header is missing"})
			return
		}

		headerParts := strings.Split(authHeader, " ")
		if len(headerParts) != 2 || headerParts[0] != "Bearer" {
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
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "Invalid token: " + err.Error()})
			return
		}

		if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
			userIDFloat, _ := claims["user_id"].(float64)
			audClaim, _ := claims["aud"].([]interface{})
			userRole, _ := audClaim[0].(string)
			userID := int64(userIDFloat)

			parentCtx := c.Request.Context()
			ctxWithUser := context.WithValue(parentCtx, contextkeys.UserIDKey, userID)
			ctxWithRole := context.WithValue(ctxWithUser, contextkeys.UserRoleKey, userRole)
			ctxWithToken := context.WithValue(ctxWithRole, contextkeys.AuthTokenKey, authHeader)
			c.Request = c.Request.WithContext(ctxWithToken)

			c.Set(string(contextkeys.UserIDKey), userID)
			c.Set(string(contextkeys.UserRoleKey), userRole)

			c.Next()
		} else {
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "Invalid token"})
		}
	}
}

func (h *Handler) RoleRequired(allowedRoles ...roles.Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		_, userRole, exists := getUserClaims(c)
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "Invalid user claims in token"})
			return
		}

		isAllowed := false
		for _, allowedRole := range allowedRoles {
			if userRole == string(allowedRole) {
				isAllowed = true
				break
			}
		}

		if !isAllowed {
			logger := c.MustGet("logger").(*slog.Logger)
			logger.Warn("user role is not allowed for this endpoint")
			c.AbortWithStatusJSON(http.StatusForbidden, dto.ErrorResponse{Error: "you do not have permission to perform this action"})
			return
		}

		c.Next()
	}
}
