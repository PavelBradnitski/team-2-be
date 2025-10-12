package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/models"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/service"
)

const (
	CtxUserID   = "userID"
	CtxUserRole = "userRole"
)

// AuthMiddleware создает middleware для проверки JWT аутентификации.
func AuthMiddleware(authService *service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "отсутствует заголовок Authorization"})
			return
		}

		headerParts := strings.Split(authHeader, " ")
		if len(headerParts) != 2 || headerParts[0] != "Bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "неверный формат заголовка Authorization"})
			return
		}

		tokenString := headerParts[1]
		claims, err := authService.ValidateAccessToken(tokenString)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "невалидный токен"})
			return
		}

		c.Set(CtxUserID, claims.UserID)
		c.Set(CtxUserRole, claims.Audience[0])

		c.Next()
	}
}

// RoleAuthMiddleware создает middleware для проверки роли пользователя.
func RoleAuthMiddleware(allowedRoles ...models.UserRole) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole, exists := c.Get(CtxUserRole)
		if !exists {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "не удалось определить роль пользователя"})
			return
		}

		currentUserRole := models.UserRole(userRole.(string))
		isAllowed := false
		for _, allowedRole := range allowedRoles {
			if currentUserRole == allowedRole {
				isAllowed = true
				break
			}
		}

		if !isAllowed {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "недостаточно прав для выполнения операции"})
			return
		}

		c.Next()
	}
}
