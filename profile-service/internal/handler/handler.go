package handler

import (
	"errors"
	"net/http"
	"strconv"

	"log/slog"

	"github.com/gin-gonic/gin"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	_ "gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/docs"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/internal/dto"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/internal/repository"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/internal/service"
)

type Handler struct {
	service   service.Service
	logger    *slog.Logger
	jwtSecret string
}

func NewHandler(service service.Service, logger *slog.Logger, jwtSecret string) *Handler {
	return &Handler{
		service:   service,
		logger:    logger,
		jwtSecret: jwtSecret,
	}
}

func (h *Handler) RegisterRoutes(router *gin.Engine) {
	router.Use(gin.Recovery())
	router.Use(h.loggingMiddleware())

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := router.Group("/api/v1")
	{
		api.POST("/profile", h.authMiddleware(), h.createProfile)

		profile := api.Group("/profile/:userId")
		profile.Use(h.authMiddleware(), h.requireProfileOwner())
		{
			profile.GET("", h.getProfile)
			profile.PUT("", h.updateProfile)
			profile.POST("/photo", h.uploadPhoto)
			profile.DELETE("/photo", h.deletePhoto)
		}
		api.GET("/profiles/search", h.authMiddleware(), h.searchProfiles)
		api.POST("/profiles/batch-get", h.authMiddleware(), h.batchGetProfiles)
		internalAPI := router.Group("/api/v1/internal")
		internalAPI.Use(h.authMiddleware())
		{
			internalAPI.DELETE("/profiles/:profileId", h.deleteProfileByID)
		}
	}
}

// createProfile godoc
// @Summary      Create a new profile
// @Description  Creates a new user profile. This endpoint is for admins only.
// @Tags         Profile
// @Accept       json
// @Produce      json
// @Param        profile  body      dto.CreateProfileRequest  true  "Profile creation data"
// @Success      201        {object}  dto.CreateProfileResponse
// @Failure      400        {object}  dto.ErrorResponse
// @Failure      401        {object}  dto.ErrorResponse
// @Failure      403        {object}  dto.ErrorResponse
// @Security     BearerAuth
// @Router       /profile [post]
func (h *Handler) createProfile(c *gin.Context) {
	var req dto.CreateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid request payload"})
		return
	}

	id, err := h.service.CreateProfile(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusCreated, dto.CreateProfileResponse{ID: id})
}

// getProfile godoc
// @Summary      Get user profile
// @Description  Retrieves the profile for the specified user ID.
// @Tags         Profile
// @Produce      json
// @Param        userId   path      int  true  "User ID"
// @Success      200      {object}  dto.ProfileResponse
// @Failure      401      {object}  dto.ErrorResponse
// @Failure      403      {object}  dto.ErrorResponse
// @Failure      404      {object}  dto.ErrorResponse
// @Failure      500      {object}  dto.ErrorResponse
// @Security     BearerAuth
// @Router       /profile/{userId} [get]
func (h *Handler) getProfile(c *gin.Context) {
	userID := c.MustGet("userID").(int64)
	profile, err := h.service.GetProfile(c.Request.Context(), userID)
	if err != nil {
		if err == repository.ErrProfileNotFound {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "profile not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "failed to load profile"})
		return
	}
	c.JSON(http.StatusOK, profile)
}

// searchProfiles godoc
// @Summary Search for profiles
// @Description Searches for profiles by first name or last name and returns a list of profile IDs.
// @Tags Profile
// @Produce json
// @Param search query string true "Search query string (min 2 characters)"
// @Success 200 {object} dto.SearchProfilesResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Security BearerAuth
// @Router /profiles/search [get]
func (h *Handler) searchProfiles(c *gin.Context) {
	searchQuery := c.Query("search")
	// Простая валидация на стороне хендлера
	if len(searchQuery) < 2 {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "search query must be at least 2 characters long"})
		return
	}

	profileIDs, err := h.service.SearchProfiles(c.Request.Context(), searchQuery)
	if err != nil {
		h.logger.Error("failed to search profiles", slog.Any("error", err))
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "an internal error occurred"})
		return
	}

	c.JSON(http.StatusOK, dto.SearchProfilesResponse{ProfileIDs: profileIDs})
}

// updateProfile godoc
// @Summary      Update user profile
// @Description  Updates the first name and last name of a user profile.
// @Tags         Profile
// @Accept       json
// @Produce      json
// @Param        userId   path      int                       true  "User ID"
// @Param        profile  body      dto.UpdateProfileRequest  true  "Profile update data"
// @Success      200      {object}  dto.ProfileResponse
// @Failure      400      {object}  dto.ErrorResponse
// @Failure      401      {object}  dto.ErrorResponse
// @Failure      403      {object}  dto.ErrorResponse
// @Failure      404      {object}  dto.ErrorResponse
// @Security     BearerAuth
// @Router       /profile/{userId} [put]
func (h *Handler) updateProfile(c *gin.Context) {
	userID := c.MustGet("userID").(int64)
	var req dto.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid request payload"})
		return
	}

	profile, err := h.service.UpdateProfile(c.Request.Context(), userID, req)
	if err != nil {
		switch err {
		case repository.ErrProfileNotFound:
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "profile not found"})
		default:
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, profile)
}

// uploadPhoto godoc
// @Summary      Upload profile photo
// @Description  Uploads or replaces a user's profile photo.
// @Tags         Profile
// @Accept       multipart/form-data
// @Produce      json
// @Param        userId   path      int    true  "User ID"
// @Param        photo    formData  file   true  "Profile photo file"
// @Success      200      {object}  map[string]string
// @Failure      400      {object}  dto.ErrorResponse
// @Failure      401      {object}  dto.ErrorResponse
// @Failure      403      {object}  dto.ErrorResponse
// @Failure      500      {object}  dto.ErrorResponse
// @Security     BearerAuth
// @Router       /profile/{userId}/photo [post]
func (h *Handler) uploadPhoto(c *gin.Context) {
	userID := c.MustGet("userID").(int64)

	file, header, err := c.Request.FormFile("photo")
	if err != nil {
		file, header, err = c.Request.FormFile("avatar")
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "photo file is required"})
		return
	}
	defer file.Close()

	url, err := h.service.UploadPhoto(c.Request.Context(), userID, file, header)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"avatar_url": url})
}

// deletePhoto godoc
// @Summary      Delete profile photo
// @Description  Deletes a user's current profile photo.
// @Tags         Profile
// @Produce      json
// @Param        userId   path      int  true  "User ID"
// @Success      204      "No Content"
// @Failure      401      {object}  dto.ErrorResponse
// @Failure      403      {object}  dto.ErrorResponse
// @Failure      404      {object}  dto.ErrorResponse
// @Failure      500      {object}  dto.ErrorResponse
// @Security     BearerAuth
// @Router       /profile/{userId}/photo [delete]
func (h *Handler) deletePhoto(c *gin.Context) {
	userID := c.MustGet("userID").(int64)
	if err := h.service.DeletePhoto(c.Request.Context(), userID); err != nil {
		if err == repository.ErrProfileNotFound {
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "profile not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "failed to delete photo"})
		return
	}
	c.Status(http.StatusNoContent)
}

// batchGetProfiles godoc
// @Summary      Get multiple profiles by user IDs
// @Description  Retrieves profile information for a list of user IDs.
// @Tags         Profile
// @Accept       json
// @Produce      json
// @Param        request  body      dto.BatchGetProfilesRequest  true  "List of User IDs"
// @Success      200      {object}  dto.BatchGetProfilesResponse
// @Failure      400      {object}  dto.ErrorResponse
// @Failure      401      {object}  dto.ErrorResponse
// @Failure      500      {object}  dto.ErrorResponse
// @Security     BearerAuth
// @Router       /profiles/batch-get [post]
func (h *Handler) batchGetProfiles(c *gin.Context) {
	var req dto.BatchGetProfilesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid request payload"})
		return
	}

	if len(req.UserIDs) == 0 {
		c.JSON(http.StatusOK, dto.BatchGetProfilesResponse{Profiles: map[string]dto.ProfileResponse{}})
		return
	}

	ids := make([]int64, 0, len(req.UserIDs))
	for _, rawID := range req.UserIDs {
		id, err := strconv.ParseInt(rawID, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "userIds must contain integers"})
			return
		}
		ids = append(ids, id)
	}

	profiles, err := h.service.GetProfiles(c.Request.Context(), ids)
	if err != nil {
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.BatchGetProfilesResponse{Profiles: profiles})
}

// deleteProfileByID godoc
// @Summary      Delete profile by its ID
// @Description  Deletes a profile by its primary key. Intended for internal service-to-service communication, e.g., for transaction compensation.
// @Tags         Internal
// @Produce      json
// @Param        profileId   path      int  true  "Profile ID"
// @Success      204         "No Content"
// @Failure      404         {object}  dto.ErrorResponse
// @Failure      500         {object}  dto.ErrorResponse
// @Security     BearerAuth
// @Router       /internal/profiles/{profileId} [delete]
func (h *Handler) deleteProfileByID(c *gin.Context) {
	profileIDStr := c.Param("profileId")
	profileID, err := strconv.ParseInt(profileIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid profile ID format"})
		return
	}

	// Вызываем новый метод сервиса
	err = h.service.DeleteProfileByID(c.Request.Context(), profileID)
	if err != nil {
		if errors.Is(err, repository.ErrProfileNotFound) {
			// В случае компенсации, 404 - это не совсем ошибка. Можно вернуть 204.
			// Но для простоты оставим 404, клиент должен быть готов это обработать.
			c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "profile not found"})
			return
		}
		h.logger.Error("failed to delete profile by ID", slog.Any("error", err))
		c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "failed to delete profile"})
		return
	}

	c.Status(http.StatusNoContent)
}
