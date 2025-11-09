package handler

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/category-service/internal/dto"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/category-service/internal/repository"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/category-service/internal/service"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/category-service/pkg/config"
	"go.uber.org/fx"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	_ "gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/category-service/docs"
)

type HandlerParams struct {
	fx.In

	Service service.ICategoryService
	Log     *slog.Logger
	Config  *config.Config
}

type Handler struct {
	Service   service.ICategoryService
	log       *slog.Logger
	jwtSecret string
}

func NewHandler(p HandlerParams) *Handler {
	return &Handler{
		Service:   p.Service,
		log:       p.Log,
		jwtSecret: p.Config.JWTSecret,
	}
}

func NewRouter(h *Handler) *gin.Engine {
	router := gin.Default()
	router.RedirectTrailingSlash = false
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	h.RegisterRoutes(router)
	return router
}

func (h *Handler) RegisterRoutes(router *gin.Engine) {
	api := router.Group("/api/v1")
	{
		authorized := api.Group("/")
		authorized.Use(h.authMiddleware())
		{
			categories := authorized.Group("/categories")
			{
				categories.POST("", h.createCategory)
				categories.GET("", h.listCategories)
				categories.GET("/:id", h.getCategoryByID)
			}
		}

	}
}

// @Summary Create a new category
// @Security BearerAuth
// @Tags categories
// @Accept json
// @Produce json
// @Param category body dto.CreateCategoryInput true "Category Name"
// @Success 201 {object} dto.CreateResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse "Access denied"
// @Failure 409 {object} dto.ErrorResponse "Category already exists"
// @Failure 500 {object} dto.ErrorResponse
// @Router /categories [post]
func (h *Handler) createCategory(c *gin.Context) {
	var input dto.CreateCategoryInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: err.Error()})
		return
	}

	userRoleVal, exists := c.Get("userRole")
	if !exists {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "Invalid token: user role not found in context"})
		return
	}

	userRole, ok := userRoleVal.(string)
	if !ok {
		c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "Invalid token: user role has incorrect type"})
		return
	}

	id, err := h.Service.CreateCategory(c.Request.Context(), input, userRole)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrForbidden):
			c.JSON(http.StatusForbidden, dto.ErrorResponse{Error: err.Error()})
		case errors.Is(err, repository.ErrDuplicateCategory):
			c.JSON(http.StatusConflict, dto.ErrorResponse{Error: err.Error()})
		default:
			h.log.Error("Error creating category", slog.Any("error", err))
			c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to create category"})
		}
		return
	}
	c.JSON(http.StatusCreated, dto.CreateResponse{ID: id})
}

// @Summary List categories
// @Description Get a list of all categories, or specific categories by comma-separated IDs.
// @Tags categories
// @Produce json
// @Param ids query string false "Comma-separated list of category IDs to fetch (e.g., 1,2,3)"
// @Security BearerAuth
// @Success 200 {array} models.Category
// @Failure 400 {object} dto.ErrorResponse "Invalid IDs format"
// @Failure 500 {object} dto.ErrorResponse "Internal server error"
// @Router /categories [get]
func (h *Handler) listCategories(c *gin.Context) {
	// Проверяем, есть ли query-параметр 'ids'
	idsQuery := c.Query("ids")

	// СЦЕНАРИЙ 1: Запрос по конкретным ID
	if idsQuery != "" {
		strIDs := strings.Split(idsQuery, ",")
		ids := make([]int64, 0, len(strIDs))

		for _, strID := range strIDs {
			id, err := strconv.ParseInt(strings.TrimSpace(strID), 10, 64)
			if err != nil {
				c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: fmt.Sprintf("Invalid ID format: '%s'", strID)})
				return
			}
			ids = append(ids, id)
		}

		categories, err := h.Service.GetCategoriesByIDs(c.Request.Context(), ids)
		if err != nil {
			h.log.Error("Error getting categories by IDs", slog.Any("error", err))
			c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to retrieve categories"})
			return
		}
		c.JSON(http.StatusOK, categories)
		return
	}

	// СЦЕНАРИЙ 2: Запрос всех категорий (поведение по умолчанию)
	categories, err := h.Service.ListCategories(c.Request.Context())
	if err != nil {
		h.log.Error("Error listing all categories", slog.Any("error", err))
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to retrieve categories"})
		return
	}
	c.JSON(http.StatusOK, categories)
}

// @Summary Get a category by ID
// @Security BearerAuth
// @Tags categories
// @Produce json
// @Param id path int true "Category ID"
// @Success 200 {object} models.Category
// @Failure 400 {object} dto.ErrorResponse "Invalid ID format"
// @Failure 404 {object} dto.ErrorResponse "Category not found"
// @Failure 500 {object} dto.ErrorResponse "Internal server error"
// @Router /categories/{id} [get]
func (h *Handler) getCategoryByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "Invalid category ID format"})
		return
	}

	category, err := h.Service.GetCategoryByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrCategoryNotFound) {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: err.Error()})
			return
		}
		h.log.Error("Error getting category by ID", slog.Any("error", err))
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "Failed to retrieve category"})
		return
	}

	c.JSON(http.StatusOK, category)
}
