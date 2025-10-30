package handler

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	_ "gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/interaction-service/docs"
)

// NewRouter - это провайдер для Gin.
func NewRouter(h *Handler) *gin.Engine {
	router := gin.Default()

	// Используем более гибкий CORS middleware
	router.Use(cors.Default())

	// Регистрация роутов
	h.RegisterRoutes(router)

	// Swagger роуты
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	return router
}
