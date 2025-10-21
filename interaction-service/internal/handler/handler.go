package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/interaction-service/internal/models"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/interaction-service/internal/repository"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/interaction-service/internal/service"
)

// ErrorResponse defines the structure for API error responses.
type ErrorResponse struct {
	Error string `json:"error" example:"Invalid document ID"`
}

type Handler struct {
	service   service.InteractionService
	jwtSecret string
}

func NewHandler(service service.InteractionService, jwtSecret string) *Handler {
	return &Handler{
		service:   service,
		jwtSecret: jwtSecret,
	}
}

// RegisterRoutes регистрирует все эндпоинты сервиса.
func (h *Handler) RegisterRoutes(router *gin.Engine) {
	internalRoutes := router.Group("/internal")
	{
		internalRoutes.GET("/interactions/counts", h.getInteractionCounts)
		internalRoutes.GET("/interactions/data", h.getInteractionData)
	}
	api := router.Group("/api")
	{
		// Группа, требующая авторизации
		authorized := api.Group("/")
		authorized.Use(h.authMiddleware())
		{
			docs := authorized.Group("/documents/:document_id")
			{
				docs.POST("/like", h.likeDocument)
				docs.DELETE("/like", h.unlikeDocument)
				docs.POST("/read", h.markAsRead)
				docs.POST("/comments", h.createComment)
				docs.GET("/comments", h.listComments)
				docs.GET("/read_by", h.listReadByUsers)
			}
			// Эндпоинт для удаления комментария вынесен, чтобы следовать REST-конвенции
			// (действуем над ресурсом 'comments', а не 'documents')
			authorized.DELETE("/comments/:comment_id", h.deleteComment)
		}
	}
}

// getUserID извлекает userID из контекста Gin.
func getUserID(c *gin.Context) (int64, bool) {
	idVal, exists := c.Get("userID")
	if !exists {
		return 0, false
	}
	userID, ok := idVal.(int64)
	return userID, ok
}

func (h *Handler) likeDocument(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "Invalid user claims"})
		return
	}
	docID, err := strconv.ParseInt(c.Param("document_id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid document ID"})
		return
	}

	if err := h.service.LikeDocument(c.Request.Context(), docID, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to like document"})
		return
	}

	c.Status(http.StatusOK)
}

func (h *Handler) unlikeDocument(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "Invalid user claims"})
		return
	}
	docID, err := strconv.ParseInt(c.Param("document_id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid document ID"})
		return
	}

	err = h.service.UnlikeDocument(c.Request.Context(), docID, userID)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrNotFound):
			c.JSON(http.StatusNotFound, ErrorResponse{Error: "like not found"})
		default:
			log.Printf("ERROR: failed to unlike document: %v", err)
			c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to unlike document"})
		}
		return
	}

	c.Status(http.StatusOK)
}

func (h *Handler) createComment(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "Invalid user claims"})
		return
	}
	docID, err := strconv.ParseInt(c.Param("document_id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid document ID"})
		return
	}

	var req models.CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	comment := models.Comment{
		DocumentID: docID,
		UserID:     userID,
		Text:       req.Text,
	}

	commentID, err := h.service.CreateComment(c.Request.Context(), comment)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create comment"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"comment_id": commentID})
}

func (h *Handler) deleteComment(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "Invalid user claims"})
		return
	}
	commentID, err := strconv.ParseInt(c.Param("comment_id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid comment ID"})
		return
	}

	err = h.service.RemoveComment(c.Request.Context(), commentID, userID)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrNotFound):
			c.JSON(http.StatusNotFound, ErrorResponse{Error: "comment not found"})
		case errors.Is(err, repository.ErrForbidden):
			c.JSON(http.StatusForbidden, ErrorResponse{Error: "you can only delete your own comments"})
		default:
			log.Printf("ERROR: failed to delete comment: %v", err)
			c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to delete comment"})
		}
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *Handler) markAsRead(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, ErrorResponse{Error: "Invalid user claims"})
		return
	}
	docID, err := strconv.ParseInt(c.Param("document_id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid document ID"})
		return
	}

	if err := h.service.MarkAsRead(c.Request.Context(), docID, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to mark as read"})
		return
	}

	c.Status(http.StatusOK)
}

// getInteractionCounts обрабатывает запрос на получение статистики по документам.
func (h *Handler) getInteractionCounts(c *gin.Context) {
	docIDsStr := c.Query("doc_ids")
	if docIDsStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "query parameter 'doc_ids' is required"})
		return
	}

	idStrs := strings.Split(docIDsStr, ",")
	docIDs := make([]int64, 0, len(idStrs))

	for _, idStr := range idStrs {
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid document ID in 'doc_ids' list"})
			return
		}
		docIDs = append(docIDs, id)
	}

	counts, err := h.service.GetCountsForDocuments(c.Request.Context(), docIDs)
	if err != nil {
		log.Printf("ERROR: failed to get interaction counts: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get interaction counts"})
		return
	}

	c.JSON(http.StatusOK, counts)
}

func (h *Handler) getInteractionData(c *gin.Context) {
	docIDsStr := c.Query("doc_ids")
	if docIDsStr == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "query parameter 'doc_ids' is required"})
		return
	}

	idStrs := strings.Split(docIDsStr, ",")
	docIDs := make([]int64, 0, len(idStrs))
	for _, idStr := range idStrs {
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid document ID in 'doc_ids' list"})
			return
		}
		docIDs = append(docIDs, id)
	}

	currentUserIDStr := c.Query("current_user_id")
	if currentUserIDStr == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "query parameter 'current_user_id' is required"})
		return
	}
	currentUserID, err := strconv.ParseInt(currentUserIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid current_user_id"})
		return
	}

	data, err := h.service.GetInteractionDataForDocuments(c.Request.Context(), docIDs, currentUserID)
	if err != nil {
		log.Printf("ERROR: failed to get interaction data: %v", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to get interaction data"})
		return
	}

	c.JSON(http.StatusOK, data)
}

// Вспомогательная функция для парсинга параметров пагинации
func parsePaginationParams(c *gin.Context) (limit, offset int) {
	limitStr := c.DefaultQuery("limit", "20")
	pageStr := c.DefaultQuery("page", "1")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 20
	}

	page, err := strconv.Atoi(pageStr)
	if err != nil || page <= 0 {
		page = 1
	}

	offset = (page - 1) * limit
	return limit, offset
}

func (h *Handler) listComments(c *gin.Context) {
	docID, err := strconv.ParseInt(c.Param("document_id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid document ID"})
		return
	}

	limit, offset := parsePaginationParams(c)

	comments, err := h.service.ListComments(c.Request.Context(), docID, limit, offset)
	if err != nil {
		log.Printf("ERROR: failed to list comments: %v", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to list comments"})
		return
	}

	// Трансформируем результат для API ответа
	response := make([]models.CommentResponse, len(comments))
	for i, comment := range comments {
		response[i] = models.CommentResponse{
			ID:        comment.ID,
			Text:      comment.Text,
			CreatedAt: comment.CreatedAt,
			Author: models.AuthorInfo{
				ID: comment.UserID, // Пока заполняем только ID
			},
		}
	}

	c.JSON(http.StatusOK, response)
}

func (h *Handler) listReadByUsers(c *gin.Context) {
	docID, err := strconv.ParseInt(c.Param("document_id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid document ID"})
		return
	}

	limit, offset := parsePaginationParams(c)

	statuses, err := h.service.ListReadByUsers(c.Request.Context(), docID, limit, offset)
	if err != nil {
		log.Printf("ERROR: failed to list read statuses: %v", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to list read statuses"})
		return
	}

	// Трансформируем результат - нам нужен только список авторов
	response := make([]models.AuthorInfo, len(statuses))
	for i, status := range statuses {
		response[i] = models.AuthorInfo{
			ID: status.UserID, // Пока заполняем только ID
		}
	}

	c.JSON(http.StatusOK, response)
}
