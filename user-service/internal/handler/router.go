package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-1-auth-definitions/roles"
	_ "gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/docs"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/service"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/pkg/config"
)

// SetupRouter настраивает и возвращает экземпляр Gin роутера.
func SetupRouter(cfg *config.Config, userHandler *UserHandler, authHandler *AuthHandler, authService service.AuthServiceProvider) *gin.Engine {
	router := gin.Default()

	router.RedirectTrailingSlash = false

	// Настройка роутов
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	api := router.Group("/api/v1")
	{

		authAPI := api.Group("/auth")
		{
			authAPI.POST("/set-password", authHandler.SetPassword)
			authAPI.POST("/login", authHandler.Login)
			authAPI.POST("/refresh", authHandler.Refresh)
			authAPI.POST("/logout", authHandler.Logout)
		}

		usersAPI := api.Group("/users")
		usersAPI.Use(AuthMiddleware(authService))
		{
			usersAPI.OPTIONS("", func(c *gin.Context) {
				c.Status(http.StatusNoContent)
			})
			usersAPI.OPTIONS("/:id", func(c *gin.Context) {
				c.Status(http.StatusNoContent)
			})

			usersAPI.GET("", userHandler.ListUsers)

			usersAPI.GET("/:id", RequireSelfOrAdminMiddleware(), userHandler.GetUserByID)
			usersAPI.POST("", RoleAuthMiddleware(roles.Admin), userHandler.CreateUser)
			usersAPI.PUT("/:id/role", RoleAuthMiddleware(roles.Admin), userHandler.UpdateUserRole)
			usersAPI.POST("/batch-get-profiles", userHandler.BatchGetProfileIDs)
		}
	}
	return router
}
