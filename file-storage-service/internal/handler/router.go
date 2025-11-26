package handler

import (
	_ "github.com/PavelBradnitski/team-2-be/file-storage-service/docs"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// NewRouter - это провайдер для Gin.
func NewRouter(h *FileHandler) *gin.Engine {
	router := gin.Default()

	// Используем более гибкий CORS middleware
	router.Use(cors.Default())

	// Регистрация роутов
	h.RegisterRoutes(router)

	// Swagger роуты
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	return router
}
