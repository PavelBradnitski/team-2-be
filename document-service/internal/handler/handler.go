package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/dto"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/repository"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
)

// ErrorResponse defines the structure for API error responses.
type ErrorResponse struct {
	Error string `json:"error" example:"Invalid document ID"`
}

// SuccessResponse defines the structure for generic success messages.
type SuccessResponse struct {
	Message string `json:"message" example:"Document updated successfully"`
}

// CreateResponse defines the structure for the response after creating a resource.
type CreateResponse struct {
	ID int64 `json:"id" example:"1"`
}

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

func (h *Handler) authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, ErrorResponse{Error: "Authorization header is missing"})
			return
		}

		headerParts := strings.Split(authHeader, " ")
		if len(headerParts) != 2 || headerParts[0] != "Bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, ErrorResponse{Error: "Invalid Authorization header format"})
			return
		}

		tokenString := headerParts[1]

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return []byte(h.jwtSecret), nil
		})

		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, ErrorResponse{Error: "Invalid token: " + err.Error()})
			return
		}

		if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
			userIDFloat, ok := claims["user_id"].(float64)
			if !ok {
				c.AbortWithStatusJSON(http.StatusUnauthorized, ErrorResponse{Error: "Invalid token: user_id claim is missing or not a number"})
				return
			}

			audClaim, ok := claims["aud"].([]interface{})
			if !ok || len(audClaim) == 0 {
				c.AbortWithStatusJSON(http.StatusUnauthorized, ErrorResponse{Error: "Invalid token: aud claim is missing"})
				return
			}
			userRole, ok := audClaim[0].(string)
			if !ok {
				c.AbortWithStatusJSON(http.StatusUnauthorized, ErrorResponse{Error: "Invalid token: user role in aud claim is not a string"})
				return
			}

			c.Set("userID", int64(userIDFloat))
			c.Set("userRole", userRole)
			c.Next()
		} else {
			c.AbortWithStatusJSON(http.StatusUnauthorized, ErrorResponse{Error: "Invalid token"})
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
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /documents [post]
func (h *Handler) createDocument(c *gin.Context) {
	var input dto.CreateDocumentInput
	dataString := c.PostForm("data")
	if err := json.Unmarshal([]byte(dataString), &input); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid JSON in 'data' form field: " + err.Error()})
		return
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "File 'file' is missing: " + err.Error()})
		return
	}
	file, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to open uploaded file"})
		return
	}
	defer file.Close()

	authorID, _, exists := getUserClaims(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "Invalid user claims in token"})
		return
	}

	docID, err := h.service.CreateDocument(c.Request.Context(), input, authorID, fileHeader.Filename, file)
	if err != nil {
		log.Printf("Error creating document: %v", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to create document"})
		return
	}

	c.JSON(http.StatusCreated, CreateResponse{ID: docID})
}

func (h *Handler) getDocumentByID(c *gin.Context) {
	idParam := c.Param("id")
	docID, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "Invalid document ID"})
		return
	}
	userID, _, exists := getUserClaims(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "Invalid user claims in token"})
		return
	}
	response, err := h.service.GetDocumentDetails(c.Request.Context(), docID, userID)
	if err != nil {
		log.Printf("Failed to retrieve documents: %v\n", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to retrieve documents"})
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
// @Failure 500 {object} ErrorResponse
// @Router /documents [get]
func (h *Handler) listDocuments(c *gin.Context) {
	// Получаем userID и userRole из токена
	userID, userRole, exists := getUserClaims(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "Invalid user claims in token"})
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
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to retrieve documents"})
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
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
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
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "Invalid user claims in token"})
		return
	}

	err = h.service.UpdateDocument(c.Request.Context(), id, userID, userRole, input)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrDocumentNotFound):
			c.JSON(http.StatusNotFound, ErrorResponse{Error: err.Error()})
		case errors.Is(err, service.ErrForbidden):
			c.JSON(http.StatusForbidden, ErrorResponse{Error: err.Error()})
		default:
			log.Printf("Error updating document: %v", err)
			c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to update document"})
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
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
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
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "Invalid user claims in token"})
		return
	}

	err = h.service.PatchDocument(c.Request.Context(), id, userID, userRole, input)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrDocumentNotFound):
			c.JSON(http.StatusNotFound, ErrorResponse{Error: err.Error()})
		case errors.Is(err, service.ErrForbidden):
			c.JSON(http.StatusForbidden, ErrorResponse{Error: err.Error()})
		default:
			log.Printf("Error patching document: %v", err)
			c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to patch document"})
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
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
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
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "Invalid user claims in token"})
		return
	}

	err = h.service.DeleteDocument(c.Request.Context(), id, userID, userRole)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrDocumentNotFound):
			c.JSON(http.StatusNotFound, ErrorResponse{Error: err.Error()})
		case errors.Is(err, service.ErrForbidden):
			c.JSON(http.StatusForbidden, ErrorResponse{Error: err.Error()})
		default:
			log.Printf("Error deleting document: %v", err)
			c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "Failed to delete document"})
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
