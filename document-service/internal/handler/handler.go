package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-1-auth-definitions/roles"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/dto"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/repository"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// Handler инкапсулирует логику обработки HTTP-запросов.
type Handler struct {
	service   service.DocumentServicer
	jwtSecret string
	logger    *slog.Logger
}

// NewHandler
func NewHandler(s service.DocumentServicer, jwtSecret string, logger *slog.Logger) *Handler {
	return &Handler{
		service:   s,
		jwtSecret: jwtSecret,
		logger:    logger,
	}
}

// RegisterRoutes регистрирует все маршруты для сервиса документов.
func (h *Handler) RegisterRoutes(router *gin.Engine) {
	router.Use(h.loggingMiddleware())
	api := router.Group("/api/v1")
	{
		authorized := api.Group("/")
		authorized.Use(h.authMiddleware())
		{
			docs := authorized.Group("/documents")
			{
				docs.POST("", h.RoleRequired(roles.Admin, roles.HR), h.createDocument)
				docs.GET("", h.listDocuments)
				docs.GET("/:id", h.getDocumentByID)
				docs.PUT("/:id", h.RoleRequired(roles.Admin, roles.HR), h.updateDocument)
				docs.PATCH("/:id", h.RoleRequired(roles.Admin, roles.HR), h.patchDocument)
				docs.DELETE("/:id", h.RoleRequired(roles.Admin), h.deleteDocument)
			}
		}
	}
}

func (h *Handler) loggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		requestID := uuid.NewString()

		reqLogger := h.logger.With(
			slog.String("request_id", requestID),
			slog.String("method", c.Request.Method),
			slog.String("path", c.Request.URL.Path),
		)

		reqLogger.Info("request started")

		c.Set("logger", reqLogger)

		c.Next()

		latency := time.Since(start)
		reqLogger.Info("request completed",
			slog.Int("status", c.Writer.Status()),
			slog.Duration("latency", latency),
		)
	}
}

func getUserClaims(c *gin.Context) (userID int64, userRole string, exists bool) {
	idVal, ok1 := c.Get("userID")
	roleVal, ok2 := c.Get("userRole")
	if !ok1 || !ok2 {
		return 0, "", false
	}
	userID, ok1 = idVal.(int64)
	userRole, ok2 = roleVal.(string)
	if !ok1 || !ok2 {
		return 0, "", false
	}
	return userID, userRole, true
}

// @Summary Create a new document
// @Description Adds a new document with a file. Request must be multipart/form-data.
// @Tags documents
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "The document file to upload"
// @Param data formData string true "JSON string with document metadata (title, category, visible_to)"
// @Security BearerAuth
// @Success 201 {object} dto.CreateResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /documents [post]
func (h *Handler) createDocument(c *gin.Context) {
	logger := c.MustGet("logger").(*slog.Logger)

	authorID, _, exists := getUserClaims(c)
	if !exists {
		logger.Warn("invalid user claims in token")
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "Invalid user claims in token"})
		return
	}

	logger = logger.With(slog.Int64("user_id", authorID))

	var input dto.CreateDocumentInput
	dataString := c.PostForm("data")
	if err := json.Unmarshal([]byte(dataString), &input); err != nil {
		logger.Warn("failed to unmarshal form data", slog.Any("error", err))
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid JSON in 'data' form field: " + err.Error()})
		return
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		logger.Warn("form file is missing", slog.Any("error", err))
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "File 'file' is missing: " + err.Error()})
		return
	}
	file, err := fileHeader.Open()
	if err != nil {
		logger.Error("failed to open uploaded file", slog.Any("error", err))
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to open uploaded file"})
		return
	}
	defer file.Close()

	docID, err := h.service.CreateDocument(c.Request.Context(), input, authorID, fileHeader.Filename, file)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrTitleTooLong), errors.Is(err, service.ErrTitleInvalidChars), errors.Is(err, service.ErrRoleInvalid):
			logger.Warn("document creation validation failed", slog.Any("error", err))
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: err.Error()})
		case errors.Is(err, service.ErrCategoryNotFound):
			logger.Warn("document creation validation failed", slog.Any("error", err))
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: err.Error()})
		case errors.Is(err, service.ErrRoleInvalid):
			logger.Warn("document creation validation failed", slog.Any("error", err))
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: err.Error()})
		default:
			logger.Error("failed to create document", slog.Any("error", err))
			c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to create document"})

		}
		return
	}

	logger.Info("document created successfully", slog.Int64("doc_id", docID))

	c.JSON(http.StatusCreated, dto.CreateResponse{ID: docID})
}

// @Summary Get a single document by ID
// @Description Retrieves detailed information for a specific document, including interactions and author data.
// @Tags documents
// @Produce json
// @Param id path int true "Document ID"
// @Security BearerAuth
// @Success 200 {object} dto.DocumentResponse
// @Failure 400 {object} dto.ErrorResponse "Invalid ID format"
// @Failure 401 {object} dto.ErrorResponse "Unauthorized"
// @Failure 403 {object} dto.ErrorResponse "Forbidden"
// @Failure 404 {object} dto.ErrorResponse "Document not found"
// @Failure 500 {object} dto.ErrorResponse "Internal server error"
// @Router /documents/{id} [get]
func (h *Handler) getDocumentByID(c *gin.Context) {
	logger := c.MustGet("logger").(*slog.Logger)

	idParam := c.Param("id")
	docID, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		logger.Warn("invalid document ID format", slog.String("id", idParam), slog.Any("error", err))
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid document ID"})
		return
	}
	logger = logger.With(slog.Int64("doc_id", docID))

	userID, _, exists := getUserClaims(c)
	if !exists {
		logger.Warn("invalid user claims in token")
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "Invalid user claims in token"})
		return
	}
	logger = logger.With(slog.Int64("user_id", userID))

	response, err := h.service.GetDocumentDetails(c.Request.Context(), docID, userID)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrDocumentNotFound):
			logger.Warn("document not found", slog.Any("error", err))
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: err.Error()})
		case errors.Is(err, service.ErrForbidden):
			logger.Warn("access denied to get document details", slog.Any("error", err))
			c.JSON(http.StatusForbidden, dto.ErrorResponse{Error: err.Error()})
		default:
			logger.Error("failed to retrieve document details", slog.Any("error", err))
			c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to retrieve document details"})
		}
		return
	}

	logger.Info("document details retrieved successfully")
	c.JSON(http.StatusOK, response)
}

// @Summary List documents
// @Description Get a list of documents with optional filtering, sorting, and searching
// @Tags documents
// @Produce json
// @Param search query string false "Search term in document title"
// @Param category_id query int false "Filter by Category ID"
// @Param limit  query int false "Number of records per page (default 20)"
// @Param cursor query int64 false "ID of the document after which to start fetching. Omit for the first page."
// // @Param sort_by query string false "Field to sort by (title, created_at, category)"
// // @Param sort_order query string false "Sort order (asc, desc)"
// @Security BearerAuth
// @Success 200 {object} dto.ListDocumentsResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /documents [get]
func (h *Handler) listDocuments(c *gin.Context) {
	logger := c.MustGet("logger").(*slog.Logger)
	userID, userRole, exists := getUserClaims(c)
	if !exists {
		logger.Warn("invalid user claims in token")
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "Invalid user claims in token"})
		return
	}
	logger = logger.With(slog.Int64("user_id", userID), slog.String("user_role", userRole))

	limitStr := c.DefaultQuery("limit", "20")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 || limit > 100 {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid 'limit' parameter. Must be between 1 and 100."})
		return
	}

	cursorStr := c.Query("cursor")
	var cursor int64
	if cursorStr != "" {
		cursor, err = strconv.ParseInt(cursorStr, 10, 64)
		if err != nil || cursor < 0 {
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid 'cursor' parameter."})
			return
		}
	}

	searchTerm := c.Query("search")
	// sortBy := c.Query("sort_by")
	// sortOrder := c.Query("sort_order")
	// params := dto.ListDocumentsParams{SortBy: sortBy, SortOrder: sortOrder, Limit: limit, Cursor: cursor}
	params := dto.ListDocumentsParams{Limit: limit, Cursor: cursor}
	if searchTerm != "" {
		params.SearchTerm = &searchTerm
	}

	categoryIDStr := c.Query("category_id")
	if categoryIDStr != "" {
		categoryID, err := strconv.ParseInt(categoryIDStr, 10, 64)
		if err != nil {
			logger.Warn("invalid category_id format", slog.String("category_id", categoryIDStr), slog.Any("error", err))
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid category_id format"})
			return
		}
		params.CategoryID = &categoryID
	}
	logger.Debug("listing documents with params", slog.Any("params", params))

	result, err := h.service.ListDocuments(c.Request.Context(), params, userID, userRole)
	if err != nil {
		logger.Error("failed to list documents", slog.Any("error", err))
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to retrieve documents"})
		return
	}

	logger.Info("documents listed successfully", slog.Int("count", len(result.Documents)))
	c.JSON(http.StatusOK, dto.ListDocumentsResponse{
		Data:       result.Documents,
		NextCursor: result.NextCursor,
		HasMore:    result.HasMore,
	})
}

// @Summary Update a document fully
// @Description Replaces all fields of a document with the provided data
// @Tags documents
// @Accept json
// @Produce json
// @Param id path int true "Document ID"
// @Param document body dto.UpdateDocumentInput true "New Document Data"
// @Success 200 {object} dto.SuccessResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /documents/{id} [put]
func (h *Handler) updateDocument(c *gin.Context) {
	logger := c.MustGet("logger").(*slog.Logger)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		logger.Warn("invalid document ID format", slog.String("id", c.Param("id")), slog.Any("error", err))
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid document ID"})
		return
	}
	logger = logger.With(slog.Int64("doc_id", id))

	var input dto.UpdateDocumentInput
	if err := c.ShouldBindJSON(&input); err != nil {
		logger.Warn("failed to bind JSON for update", slog.Any("error", err))
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: err.Error()})
		return
	}

	userID, userRole, exists := getUserClaims(c)
	if !exists {
		logger.Warn("invalid user claims in token")
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "Invalid user claims in token"})
		return
	}

	logger = logger.With(slog.Int64("user_id", userID))

	err = h.service.UpdateDocument(c.Request.Context(), id, userID, userRole, input)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrDocumentNotFound):
			logger.Warn("document not found for update", slog.Any("error", err))
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: err.Error()})
		case errors.Is(err, service.ErrForbidden):
			logger.Warn("access denied for update", slog.Any("error", err))
			c.JSON(http.StatusForbidden, dto.ErrorResponse{Error: err.Error()})
		case errors.Is(err, service.ErrRoleInvalid):
			logger.Warn("invalid role provided during update", slog.Any("error", err))
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: err.Error()})
		default:
			logger.Error("failed to update document", slog.Any("error", err))
			c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to update document"})
		}
		return
	}

	logger.Info("document updated successfully")

	c.JSON(http.StatusOK, dto.SuccessResponse{Message: "Document updated successfully"})
}

// @Summary Partially update a document
// @Description Updates one or more fields of a document
// @Tags documents
// @Accept json
// @Produce json
// @Param id path int true "Document ID"
// @Param document body dto.PatchDocumentInput true "Fields to Update"
// @Success 200 {object} dto.SuccessResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /documents/{id} [patch]
func (h *Handler) patchDocument(c *gin.Context) {
	logger := c.MustGet("logger").(*slog.Logger)
	idParam := c.Param("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		logger.Warn("invalid document ID format", slog.String("id", c.Param("id")), slog.Any("error", err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid document ID"})
		return
	}

	logger = logger.With(slog.Int64("doc_id", id))

	var input dto.PatchDocumentInput
	if err := c.ShouldBindJSON(&input); err != nil {
		logger.Warn("failed to bind JSON for patch", slog.Any("error", err))
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: err.Error()})
		return
	}

	userID, userRole, exists := getUserClaims(c)
	if !exists {
		logger.Warn("invalid user claims in token")
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "Invalid user claims in token"})
		return
	}
	logger = logger.With(slog.Int64("user_id", userID))

	err = h.service.PatchDocument(c.Request.Context(), id, userID, userRole, input)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrDocumentNotFound):
			logger.Warn("document not found for patch", slog.Any("error", err))
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: err.Error()})
		case errors.Is(err, service.ErrForbidden):
			logger.Warn("access denied for patch", slog.Any("error", err))
			c.JSON(http.StatusForbidden, dto.ErrorResponse{Error: err.Error()})
		case errors.Is(err, service.ErrRoleInvalid):
			logger.Warn("invalid role provided during patch", slog.Any("error", err))
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: err.Error()})
		default:
			logger.Error("failed to patch document", slog.Any("error", err))
			c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to patch document"})
		}
		return
	}

	logger.Info("document patched successfully")
	c.JSON(http.StatusOK, dto.SuccessResponse{Message: "Document patched successfully"})
}

// @Summary Delete a document
// @Description Deletes a document by its ID
// @Tags documents
// @Produce json
// @Param id path int true "Document ID"
// @Success 204 "No Content"
// @Failure 400 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /documents/{id} [delete]
func (h *Handler) deleteDocument(c *gin.Context) {
	logger := c.MustGet("logger").(*slog.Logger)
	idParam := c.Param("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		logger.Warn("invalid document ID format", slog.String("id", c.Param("id")), slog.Any("error", err))
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid document ID"})
		return
	}

	userID, userRole, exists := getUserClaims(c)
	if !exists {
		logger.Warn("invalid user claims in token")
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "Invalid user claims in token"})
		return
	}
	logger = logger.With(slog.Int64("user_id", userID))

	err = h.service.DeleteDocument(c.Request.Context(), id, userID, userRole)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrDocumentNotFound):
			logger.Warn("document not found for deletion", slog.Any("error", err))
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: err.Error()})
		case errors.Is(err, service.ErrForbidden):
			logger.Warn("access denied for deletion", slog.Any("error", err))
			c.JSON(http.StatusForbidden, dto.ErrorResponse{Error: err.Error()})
		default:
			logger.Error("failed to delete document", slog.Any("error", err))
			c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to delete document"})
		}
		return
	}

	logger.Info("document deleted successfully")
	c.Status(http.StatusNoContent)
}
