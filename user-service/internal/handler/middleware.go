package handler

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-1-auth-definitions/roles"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/contextkeys"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/service"
)

// AuthMiddleware создает middleware для проверки JWT аутентификации.
func AuthMiddleware(authService service.AuthServiceProvider) gin.HandlerFunc {
	return func(c *gin.Context) {

		if c.Request.Method == "OPTIONS" {
			c.Next()
			return
		}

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

		parentCtx := c.Request.Context()

		ctxWithUser := context.WithValue(parentCtx, contextkeys.UserIDKey, claims.UserID)
		ctxWithRole := context.WithValue(ctxWithUser, contextkeys.UserRoleKey, claims.Audience[0])
		ctxWithToken := context.WithValue(ctxWithRole, contextkeys.AuthTokenKey, authHeader)

		c.Request = c.Request.WithContext(ctxWithToken)

		c.Set(string(contextkeys.UserIDKey), claims.UserID)
		c.Set(string(contextkeys.UserRoleKey), claims.Audience[0])
		c.Set(string(contextkeys.AuthTokenKey), authHeader)

		c.Next()
	}
}

// RoleAuthMiddleware создает middleware для проверки роли пользователя.
func RoleAuthMiddleware(allowedRoles ...roles.Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole, exists := c.Get(string(contextkeys.UserRoleKey))
		if !exists {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "не удалось определить роль пользователя"})
			return
		}

		currentUserRole := roles.Role(userRole.(string))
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

// RequireSelfOrAdminMiddleware проверяет, что запрашиваемый ресурс принадлежит
// аутентифицированному пользователю, или что пользователь является администратором.
// Он сравнивает ID из токена с ID из параметра URL (:id).
func RequireSelfOrAdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		userRoleValue, _ := c.Get(string(contextkeys.UserRoleKey))
		authenticatedUserIDValue, _ := c.Get(string(contextkeys.UserIDKey))

		if role, ok := userRoleValue.(string); ok && roles.Role(role) == roles.Admin {
			c.Next()
			return
		}

		authenticatedUserID, ok := authenticatedUserIDValue.(int64)
		if !ok {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Неверный тип ID пользователя в контексте"})
			return
		}

		requestedUserIDStr := c.Param("id")
		requestedUserID, err := strconv.ParseInt(requestedUserIDStr, 10, 64)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "ID пользователя в URL должен быть числом"})
			return
		}

		if authenticatedUserID != requestedUserID {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Доступ запрещен: вы не можете просматривать профиль другого пользователя"})
			return
		}

		c.Next()
	}
}
