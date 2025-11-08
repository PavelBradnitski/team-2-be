package handler

import (
	"log/slog"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	_ "gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/docs"
)

func NewRouter(h *Handler, logger *slog.Logger) *gin.Engine {
	// Устанавливаем Gin в режим релиза, чтобы избежать лишних логов от самого Gin.
	// Наш slog будет заниматься логированием.
	gin.SetMode(gin.ReleaseMode)
	router := gin.New() // Используем New вместо Default, чтобы контролировать middleware

	// Добавляем middleware для восстановления после паник
	router.Use(gin.Recovery())

	router.RedirectTrailingSlash = false

	// Наш кастомный middleware для логирования
	router.Use(h.loggingMiddleware())

	// Swagger UI
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Регистрируем основные маршруты приложения
	h.RegisterRoutes(router)

	logger.Info("router configured successfully")
	return router
}
