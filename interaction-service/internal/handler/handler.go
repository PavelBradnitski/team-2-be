package handler

import (
	"errors"
	"log/slog"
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

// CreateCommentResponse defines the structure for the create comment response.
type CreateCommentResponse struct {
	CommentID int64 `json:"comment_id" example:"1"`
}

type Handler struct {
	service   service.InteractionService
	jwtSecret string
	log       *slog.Logger
}

func NewHandler(service service.InteractionService, jwtSecret string, log *slog.Logger) *Handler {
	return &Handler{
		service:   service,
		jwtSecret: jwtSecret,
		log:       log,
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

// @Summary      Like a document
// @Description  Adds a 'like' from the current user to a specified document.
// @Tags         Interactions
// @Security     ApiKeyAuth
// @Accept       json
// @Produce      json
// @Param        document_id   path      int  true  "Document ID"
// @Success      200
// @Failure      400  {object}  ErrorResponse
// @Failure      401  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /api/documents/{document_id}/like [post]
func (h *Handler) likeDocument(c *gin.Context) {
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

	created, err := h.service.LikeDocument(c.Request.Context(), docID, userID)
	if err != nil {
		h.log.Error("failed to process like",
			slog.Any("error", err),
			slog.Int64("user_id", userID),
			slog.Int64("document_id", docID),
		)
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to process like"})
		return
	}

	if created {
		h.log.Info("like created", slog.Int64("user_id", userID), slog.Int64("document_id", docID))
		c.Status(http.StatusCreated)
	} else {
		c.JSON(http.StatusConflict, ErrorResponse{Error: "like already exists"})
	}
}

// @Summary      Unlike a document
// @Description  Removes a 'like' from the current user for a specified document.
// @Tags         Interactions
// @Security     ApiKeyAuth
// @Accept       json
// @Produce      json
// @Param        document_id   path      int  true  "Document ID"
// @Success      200
// @Failure      400  {object}  ErrorResponse
// @Failure      401  {object}  ErrorResponse
// @Failure      404  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /api/documents/{document_id}/like [delete]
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
			h.log.Error("failed to unlike document",
				slog.Any("error", err),
				slog.Int64("user_id", userID),
				slog.Int64("document_id", docID),
			)
			c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to unlike document"})
		}
		return
	}

	h.log.Info("like removed", slog.Int64("user_id", userID), slog.Int64("document_id", docID))

	c.Status(http.StatusOK)
}

// @Summary      Create a comment
// @Description  Adds a new comment from the current user to a specified document.
// @Tags         Interactions
// @Security     ApiKeyAuth
// @Accept       json
// @Produce      json
// @Param        document_id   path      int  true  "Document ID"
// @Param        comment   body    models.CreateCommentRequest  true  "Comment Text"
// @Success      201  {object}  CreateCommentResponse
// @Failure      400  {object}  ErrorResponse
// @Failure      401  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /api/documents/{document_id}/comments [post]
func (h *Handler) createComment(c *gin.Context) {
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

	var req models.CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}

	comment := models.Comment{
		DocumentID: docID,
		UserID:     userID,
		Text:       req.Text,
	}

	commentID, err := h.service.CreateComment(c.Request.Context(), comment)
	if err != nil {
		h.log.Error("failed to create comment",
			slog.Any("error", err),
			slog.Int64("user_id", userID),
			slog.Int64("document_id", docID),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create comment"})
		return
	}

	h.log.Info("comment created",
		slog.Int64("comment_id", commentID),
		slog.Int64("user_id", userID),
		slog.Int64("document_id", docID),
	)

	c.JSON(http.StatusCreated, gin.H{"comment_id": commentID})
}

// @Summary      Delete a comment
// @Description  Deletes a comment if the current user is the author.
// @Tags         Interactions
// @Security     ApiKeyAuth
// @Accept       json
// @Produce      json
// @Param        comment_id   path      int  true  "Comment ID"
// @Success      204
// @Failure      400  {object}  ErrorResponse
// @Failure      401  {object}  ErrorResponse
// @Failure      403  {object}  ErrorResponse
// @Failure      404  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /api/comments/{comment_id} [delete]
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
			h.log.Error("failed to delete comment",
				slog.Any("error", err),
				slog.Int64("user_id", userID),
				slog.Int64("comment_id", commentID),
			)
			c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to delete comment"})
		}
		return
	}

	h.log.Info("comment deleted", slog.Int64("user_id", userID), slog.Int64("comment_id", commentID))

	c.Status(http.StatusNoContent)
}

// @Summary      Mark a document as read
// @Description  Adds a 'read' status for the current user on a specified document.
// @Tags         Interactions
// @Security     ApiKeyAuth
// @Accept       json
// @Produce      json
// @Param        document_id   path      int  true  "Document ID"
// @Success      200
// @Failure      400  {object}  ErrorResponse
// @Failure      401  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /api/documents/{document_id}/read [post]
func (h *Handler) markAsRead(c *gin.Context) {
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

	if err := h.service.MarkAsRead(c.Request.Context(), docID, userID); err != nil {
		h.log.Error("failed to mark as read",
			slog.Any("error", err),
			slog.Int64("user_id", userID),
			slog.Int64("document_id", docID),
		)
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to mark as read"})
		return
	}

	h.log.Info("document marked as read", slog.Int64("user_id", userID), slog.Int64("document_id", docID))

	c.Status(http.StatusOK)
}

// @Summary      Get interaction counts for multiple documents
// @Description  Internal endpoint to get aggregated counts of likes, comments, and reads for a list of document IDs.
// @Tags         Internal
// @Accept       json
// @Produce      json
// @Param        doc_ids   query      string  true  "Comma-separated list of document IDs" example("101,102,103")
// @Success      200  {object}  map[string]models.InteractionCounts
// @Failure      400  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /internal/interactions/counts [get]
func (h *Handler) getInteractionCounts(c *gin.Context) {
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

	counts, err := h.service.GetCountsForDocuments(c.Request.Context(), docIDs)
	if err != nil {
		h.log.Error("failed to get interaction counts",
			slog.Any("error", err),
			slog.Any("document_ids", docIDs),
		)
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "failed to get interaction counts"})
		return
	}

	c.JSON(http.StatusOK, counts)
}

// @Summary      Get detailed interaction data for multiple documents
// @Description  Internal endpoint to get aggregated counts and user-specific status (liked/read) for a list of documents.
// @Tags         Internal
// @Accept       json
// @Produce      json
// @Param        doc_ids         query      string  true  "Comma-separated list of document IDs" example("101,102,103")
// @Param        current_user_id query      int     true  "The ID of the user viewing the documents" example("123")
// @Success      200  {object}  map[string]models.InteractionData
// @Failure      400  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /internal/interactions/data [get]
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
		h.log.Error("failed to get interaction data", slog.Any("error", err))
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

// @Summary      List comments for a document
// @Description  Retrieves a paginated list of comments for a specified document.
// @Tags         Interactions
// @Security     ApiKeyAuth
// @Accept       json
// @Produce      json
// @Param        document_id   path      int  true  "Document ID"
// @Param        page          query     int  false "Page number" default(1)
// @Param        limit         query     int  false "Items per page" default(20)
// @Success      200  {array}   models.CommentResponse
// @Failure      400  {object}  ErrorResponse
// @Failure      401  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /api/documents/{document_id}/comments [get]
func (h *Handler) listComments(c *gin.Context) {
	docID, err := strconv.ParseInt(c.Param("document_id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid document ID"})
		return
	}

	limit, offset := parsePaginationParams(c)

	comments, err := h.service.ListComments(c.Request.Context(), docID, limit, offset)
	if err != nil {
		h.log.Error("failed to list comments", slog.Any("error", err))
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

// @Summary      List users who have read a document
// @Description  Retrieves a paginated list of users who have marked a document as read.
// @Tags         Interactions
// @Security     ApiKeyAuth
// @Accept       json
// @Produce      json
// @Param        document_id   path      int  true  "Document ID"
// @Param        page          query     int  false "Page number" default(1)
// @Param        limit         query     int  false "Items per page" default(20)
// @Success      200  {array}   models.AuthorInfo
// @Failure      400  {object}  ErrorResponse
// @Failure      401  {object}  ErrorResponse
// @Failure      500  {object}  ErrorResponse
// @Router       /api/documents/{document_id}/read_by [get]
func (h *Handler) listReadByUsers(c *gin.Context) {
	docID, err := strconv.ParseInt(c.Param("document_id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid document ID"})
		return
	}

	limit, offset := parsePaginationParams(c)

	statuses, err := h.service.ListReadByUsers(c.Request.Context(), docID, limit, offset)
	if err != nil {
		h.log.Error("failed to list read statuses",
			slog.Any("error", err),
			slog.Int64("document_id", docID),
		)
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
