package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/dto"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/repository"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/service"

	"github.com/gin-gonic/gin"
)

// Handler инкапсулирует логику обработки HTTP-запросов.
type Handler struct {
	service   *service.DocumentService
	jwtSecret string
}

// NewHandler теперь принимает секрет
func NewHandler(s *service.DocumentService, jwtSecret string) *Handler {
	return &Handler{
		service:   s,
		jwtSecret: jwtSecret,
	}
}

// RegisterRoutes регистрирует все маршруты для сервиса документов.
func (h *Handler) RegisterRoutes(router *gin.Engine) {
	api := router.Group("/api")
	{
		authorized := api.Group("/")
		authorized.Use(h.authMiddleware())
		{
			docs := authorized.Group("/documents")
			{
				docs.POST("", h.createDocument)
				docs.GET("", h.listDocuments)
				docs.GET("/:id", h.getDocumentByID)
				docs.PUT("/:id", h.updateDocument)
				docs.PATCH("/:id", h.patchDocument)
				docs.DELETE("/:id", h.deleteDocument)
			}
		}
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
// @Success 201 {object} CreateResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /documents [post]
func (h *Handler) createDocument(c *gin.Context) {
	var input dto.CreateDocumentInput
	dataString := c.PostForm("data")
	if err := json.Unmarshal([]byte(dataString), &input); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid JSON in 'data' form field: " + err.Error()})
		return
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "File 'file' is missing: " + err.Error()})
		return
	}
	file, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to open uploaded file"})
		return
	}
	defer file.Close()

	authorID, _, exists := getUserClaims(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "Invalid user claims in token"})
		return
	}

	docID, err := h.service.CreateDocument(c.Request.Context(), input, authorID, fileHeader.Filename, file)
	if err != nil {
		log.Printf("Error creating document: %v", err)
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to create document"})
		return
	}

	c.JSON(http.StatusCreated, dto.CreateResponse{ID: docID})
}

func (h *Handler) getDocumentByID(c *gin.Context) {
	idParam := c.Param("id")
	docID, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid document ID"})
		return
	}
	userID, _, exists := getUserClaims(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "Invalid user claims in token"})
		return
	}
	response, err := h.service.GetDocumentDetails(c.Request.Context(), docID, userID)
	if err != nil {
		log.Printf("Failed to retrieve documents: %v\n", err)
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to retrieve documents"})
		return
	}
	c.JSON(http.StatusOK, response)
}

// @Summary List documents
// @Description Get a list of documents with optional filtering, sorting, and searching
// @Tags documents
// @Produce json
// @Param search query string false "Search term in document title"
// @Param sort_by query string false "Field to sort by (title, created_at, category)"
// @Param sort_order query string false "Sort order (asc, desc)"
// @Security BearerAuth
// @Success 200 {array} dto.DocumentListItemResponse  // << ОБНОВЛЕНО
// @Failure 500 {object} dto.ErrorResponse
// @Router /documents [get]
func (h *Handler) listDocuments(c *gin.Context) {
	// Получаем userID и userRole из токена
	userID, userRole, exists := getUserClaims(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "Invalid user claims in token"})
		return
	}

	searchTerm := c.Query("search")
	sortBy := c.Query("sort_by")
	sortOrder := c.Query("sort_order")

	params := service.ListDocumentsParams{
		SortBy:    sortBy,
		SortOrder: sortOrder,
	}
	if searchTerm != "" {
		params.SearchTerm = &searchTerm
	}

	documents, err := h.service.ListDocuments(c.Request.Context(), params, userID, userRole)
	if err != nil {
		log.Printf("Error listing documents: %v", err)
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to retrieve documents"})
		return
	}

	c.JSON(http.StatusOK, documents)
}

// @Summary Update a document fully
// @Description Replaces all fields of a document with the provided data
// @Tags documents
// @Accept json
// @Produce json
// @Param id path int true "Document ID"
// @Param document body dto.UpdateDocumentInput true "New Document Data"
// @Success 200 {object} SuccessResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /documents/{id} [put]
func (h *Handler) updateDocument(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid document ID"})
		return
	}

	var input dto.UpdateDocumentInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// todo: check if roles in input.VisibleTo exist
	if validate := validateRoles(input.VisibleTo); !validate.IsValid {
		c.JSON(http.StatusBadRequest, gin.H{"error": validate.Message})
		return
	}

	userID, userRole, exists := getUserClaims(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "Invalid user claims in token"})
		return
	}

	err = h.service.UpdateDocument(c.Request.Context(), id, userID, userRole, input)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrDocumentNotFound):
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: err.Error()})
		case errors.Is(err, service.ErrForbidden):
			c.JSON(http.StatusForbidden, dto.ErrorResponse{Error: err.Error()})
		default:
			log.Printf("Error updating document: %v", err)
			c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to update document"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Document updated successfully"})
}

// @Summary Partially update a document
// @Description Updates one or more fields of a document
// @Tags documents
// @Accept json
// @Produce json
// @Param id path int true "Document ID"
// @Param document body dto.PatchDocumentInput true "Fields to Update"
// @Success 200 {object} SuccessResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /documents/{id} [patch]
func (h *Handler) patchDocument(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid document ID"})
		return
	}

	var input dto.PatchDocumentInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// todo: check if roles in input.VisibleTo exist
	if validate := validateRoles(*input.VisibleTo); !validate.IsValid {
		c.JSON(http.StatusBadRequest, gin.H{"error": validate.Message})
		return
	}

	userID, userRole, exists := getUserClaims(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "Invalid user claims in token"})
		return
	}

	err = h.service.PatchDocument(c.Request.Context(), id, userID, userRole, input)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrDocumentNotFound):
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: err.Error()})
		case errors.Is(err, service.ErrForbidden):
			c.JSON(http.StatusForbidden, dto.ErrorResponse{Error: err.Error()})
		default:
			log.Printf("Error patching document: %v", err)
			c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to patch document"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Document patched successfully"})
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
	idParam := c.Param("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid document ID"})
		return
	}

	userID, userRole, exists := getUserClaims(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "Invalid user claims in token"})
		return
	}

	err = h.service.DeleteDocument(c.Request.Context(), id, userID, userRole)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrDocumentNotFound):
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: err.Error()})
		case errors.Is(err, service.ErrForbidden):
			c.JSON(http.StatusForbidden, dto.ErrorResponse{Error: err.Error()})
		default:
			log.Printf("Error deleting document: %v", err)
			c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to delete document"})
		}
		return
	}

	c.Status(http.StatusNoContent)
}

func validateRoles(roles []string) (result struct {
	IsValid bool
	Message string
}) {
	// Заглушка: переписать на реальный вызов user-service для проверки ролей
	validRoles := map[string]bool{
		"admin":      true,
		"hr":         true,
		"manager":    true,
		"specialist": true,
	}
	for _, role := range roles {
		if !validRoles[role] {
			result.IsValid = false
			result.Message = fmt.Sprintf("Invalid role: %s", role)
			return
		}
	}
	result.IsValid = true
	return
}
