package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/internal/service"
)

// FileHandler обрабатывает HTTP-запросы, связанные с файлами.
type FileHandler struct {
	service service.FileService
}

// NewFileHandler создает новый экземпляр хендлера.
func NewFileHandler(s service.FileService) *FileHandler {
	return &FileHandler{service: s}
}

// RegisterRoutes регистрирует эндпоинты для файлов в роутере Gin.
func (h *FileHandler) RegisterRoutes(router *gin.Engine) {
	group := router.Group("/api/v1/files")
	{
		group.POST("", h.uploadFile)
		group.GET("/:id", h.getFile)
		group.DELETE("/:id", h.deleteFile)
	}
}

// uploadFile обрабатывает POST /api/v1/files
func (h *FileHandler) uploadFile(c *gin.Context) {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Файл не был предоставлен"})
		return
	}

	fileModel, err := h.service.UploadFile(c.Request.Context(), fileHeader)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, fileModel)
}

func (h *FileHandler) getFile(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректный ID файла"})
		return
	}

	fileData, err := h.service.GetFileData(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, fileData)
}

// deleteFile обрабатывает DELETE /api/v1/files/:id
func (h *FileHandler) deleteFile(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректный ID файла"})
		return
	}

	if err := h.service.DeleteFile(c.Request.Context(), id); err != nil {
		// Ошибка может быть как "не найдено", так и внутренняя
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Файл успешно удален"})
}
