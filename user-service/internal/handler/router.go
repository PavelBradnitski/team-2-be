package handler

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-1-auth-definitions/roles"
	_ "gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/docs"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/service"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/pkg/config"
)

// SetupRouter настраивает и возвращает экземпляр Gin роутера.
func SetupRouter(cfg *config.Config, userHandler *UserHandler, authHandler *AuthHandler, authService *service.AuthService) *gin.Engine {
	router := gin.Default()

	// Настройка CORS
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowOrigins = []string{cfg.App.FrontendURL, "http://localhost:5173"}
	corsConfig.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}
	corsConfig.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization"}
	corsConfig.AllowCredentials = true
	router.Use(cors.New(corsConfig))

	// Настройка роутов
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	api := router.Group("/api/v1")
	{
		authAPI := api.Group("/auth")
		{
			authAPI.POST("/set-password", authHandler.SetPassword)
			authAPI.POST("/login", authHandler.Login)
		}

		usersAPI := api.Group("/users")
		usersAPI.Use(AuthMiddleware(authService))
		{
			usersAPI.GET("", userHandler.ListUsers)
			usersAPI.GET("/:id", userHandler.GetUserByID)
			usersAPI.POST("", RoleAuthMiddleware(roles.Admin), userHandler.CreateUser)
			usersAPI.PUT("/:id/role", RoleAuthMiddleware(roles.Admin), userHandler.UpdateUserRole)
		}
	}
	return router
}
