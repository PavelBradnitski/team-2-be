package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/internal/dto"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/internal/service"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/pkg/config"
)

const (
	uplaodOp  = "handler.uploadFile"
	getFileOp = "handler.getFile"
	deleteOp  = "handler.deleteFile"
)

// FileHandler обрабатывает HTTP-запросы, связанные с файлами.
type FileHandler struct {
	log       *slog.Logger
	service   service.FileService
	jwtSecret string
}

// NewFileHandler создает новый экземпляр хендлера.
func NewFileHandler(log *slog.Logger, s service.FileService, cfg *config.Config) *FileHandler {
	return &FileHandler{
		log:       log,
		service:   s,
		jwtSecret: cfg.JWTSecret,
	}
}

// RegisterRoutes регистрирует эндпоинты для файлов в роутере Gin.
func (h *FileHandler) RegisterRoutes(router *gin.Engine) {
	group := router.Group("/api/v1/files", h.authMiddleware())
	{
		group.POST("", h.uploadFile)
		group.GET("/:id", h.getFile)
		group.DELETE("/:id", h.deleteFile)
	}
}

// uploadFile обрабатывает POST /api/v1/files
// @Summary Upload a file
// @Description Uploads a single PDF file to the storage. The file must be less than 20MB.
// @Tags Files
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "The PDF file to upload"
// @Success 201 {object} dto.FileUploadResponse "File metadata after successful upload"
// @Failure 400 {object} dto.GenericError "Bad Request: File not provided"
// @Failure 500 {object} dto.GenericError "Internal Server Error"
// @Router /files [post]
func (h *FileHandler) uploadFile(c *gin.Context) {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		h.log.Warn("файл не был предоставлен в запросе", slog.String("op", uplaodOp), slog.Any("error", err))
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Поле 'file' обязательно для загрузки"})
		return
	}

	h.log.Info("получен файл для загрузки", slog.String("op", uplaodOp), slog.String("filename", fileHeader.Filename), slog.Int64("size", fileHeader.Size))

	fileModel, err := h.service.UploadFile(c.Request.Context(), fileHeader)
	if err != nil {
		h.log.Error("ошибка при загрузке файла", slog.String("op", uplaodOp), slog.String("filename", fileHeader.Filename), slog.Any("error", err))
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Внутренняя ошибка сервера"})
		return
	}

	h.log.Info("файл успешно обработан", slog.String("op", uplaodOp), slog.String("id", fileModel.ID.String()))

	c.JSON(http.StatusCreated, fileModel)
}

// getFile обрабатывает GET /api/v1/files/:id
// @Summary Get file information
// @Description Retrieves a temporary URL and metadata for a specific file by its ID.
// @Tags Files
// @Produce json
// @Param id path string true "File ID" format(uuid)
// @Success 200 {object} dto.FileDisplayInfo "Success message"
// @Failure 400 {object} dto.GenericError "Bad Request: Invalid ID format"
// @Failure 404 {object} dto.GenericError "Not Found: File not found or already deleted"
// @Router /files/{id} [get]
func (h *FileHandler) getFile(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		h.log.Warn("некорректный UUID в запросе", slog.String("op", getFileOp), slog.String("id", idStr), slog.Any("error", err))
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Некорректный формат ID файла"})
		return
	}

	fileData, err := h.service.GetFileData(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			h.log.Info("файл не найден", slog.String("op", getFileOp), slog.String("id", idStr))
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "Файл не найден"})
			return
		}

		h.log.Error("ошибка при получении данных файла", slog.String("op", getFileOp), slog.String("id", idStr), slog.Any("error", err))
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Внутренняя ошибка сервера"})
		return
	}

	c.JSON(http.StatusOK, fileData)
}

// deleteFile обрабатывает DELETE /api/v1/files/:id
// @Summary Delete a file
// @Description Deletes a file from storage and its metadata from the database by its ID.
// @Tags Files
// @Produce json
// @Param id path string true "File ID" format(uuid)
// @Success 200 {object} dto.SuccessMessage "Success message"
// @Failure 400 {object} dto.GenericError "Bad Request: Invalid ID format"
// @Failure 404 {object} dto.GenericError "Not Found: File not found or already deleted"
// @Router /files/{id} [delete]
func (h *FileHandler) deleteFile(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		h.log.Warn("некорректный UUID в запросе", slog.String("op", deleteOp), slog.String("id", idStr), slog.Any("error", err))
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Некорректный формат ID файла"})
		return
	}

	if err := h.service.DeleteFile(c.Request.Context(), id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			h.log.Info("файл для удаления не найден", slog.String("op", deleteOp), slog.String("id", idStr))
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "Файл не найден"})
			return
		}

		h.log.Error("ошибка при удалении файла", slog.String("op", deleteOp), slog.String("id", idStr), slog.Any("error", err))
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Внутренняя ошибка сервера"})
		return
	}

	h.log.Info("файл успешно удален", slog.String("op", deleteOp), slog.String("id", idStr))

	c.JSON(http.StatusOK, gin.H{"message": "Файл успешно удален"})
}
