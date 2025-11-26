package handler

import (
	_ "github.com/PavelBradnitski/team-2-be/interaction-service/docs"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// NewRouter - это провайдер для Gin.
func NewRouter(h *Handler) *gin.Engine {
	router := gin.Default()

	router.RedirectTrailingSlash = false

	// Регистрация роутов
	h.RegisterRoutes(router)

	// Swagger роуты
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	return router
}
