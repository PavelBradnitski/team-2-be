package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/repository"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/service"
)

// UserHandler инкапсулирует логику обработки HTTP-запросов для пользователей.
type UserHandler struct {
	log         *slog.Logger
	userService service.UserServiceProvider
}

// NewUserHandler создает новый экземпляр UserHandler.
func NewUserHandler(log *slog.Logger, userService service.UserServiceProvider) *UserHandler {
	return &UserHandler{
		log:         log,
		userService: userService,
	}
}

// CreateUser godoc
// @Summary Создать нового пользователя
// @Description Создает нового пользователя в системе. Доступно только администраторам.
// @Tags users
// @Accept  json
// @Produce  json
// @Param   user body handler.CreateUserRequest true "Данные нового пользователя"
// @Success 201 {object} handler.UserResponse "Пользователь успешно создан"
// @Failure 400 {object} object{error=string} "Некорректные входные данные"
// @Failure 401 {object} object{error=string} "Ошибка аутентификации"
// @Failure 403 {object} object{error=string} "Недостаточно прав"
// @Failure 409 {object} object{error=string} "Пользователь с таким email уже существует"
// @Failure 500 {object} object{error=string} "Внутренняя ошибка сервера"
// @Security ApiKeyAuth
// @Router /users [post]
func (h *UserHandler) CreateUser(c *gin.Context) {
	var req CreateUserRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		h.log.Warn(
			"Ошибка парсинга JSON-запроса",
			slog.String("error", err.Error()),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректные входные данные", "details": err.Error()})
		return
	}

	args := service.CreateUserArgs{
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Email:     req.Email,
		Role:      req.Role,
	}

	user, err := h.userService.CreateUser(c.Request.Context(), args)
	if err != nil {
		if errors.Is(err, service.ErrEmailExists) {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		if errors.Is(err, service.ErrRequiredField) ||
			errors.Is(err, service.ErrRoleNotSupported) ||
			errors.Is(err, service.ErrFieldTooLong) ||
			errors.Is(err, service.ErrInvalidCharsInField) ||
			errors.Is(err, service.ErrInvalidEmailFormat) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		h.log.Error(
			"Необработанная ошибка из UserService при создании пользователя",
			slog.Any("error", err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Внутренняя ошибка сервера"})
		return
	}
	response := UserResponse{
		ID:        user.ID,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Email:     user.Email,
		Role:      string(user.Role),
		Status:    string(user.Status),
		CreatedAt: user.CreatedAt,
	}

	h.log.Info("Пользователь успешно создан", slog.Int64("user_id", user.ID))

	c.JSON(http.StatusCreated, response)
}

// ListUsers godoc
// @Summary Получить список пользователей (с курсорной пагинацией)
// @Description Возвращает список пользователей с поиском и курсорной пагинацией (для "бесконечной прокрутки").
// @Tags users
// @Produce  json
// @Param   search query string false "Строка для поиска по ID и email"
// @Param   limit  query int    false "Количество записей на странице (по умолчанию 20)"
// @Param   cursor query int64  false "ID пользователя, после которого нужно начать выборку. Для первой страницы не указывается."
// @Success 200 {object} handler.ListUsersResponse "Список пользователей с информацией для пагинации"
// @Failure 400 {object} object{error=string} "Некорректные параметры запроса"
// @Failure 401 {object} object{error=string} "Ошибка аутентификации"
// @Failure 500 {object} object{error=string} "Внутренняя ошибка сервера"
// @Security ApiKeyAuth
// @Router /users [get]
func (h *UserHandler) ListUsers(c *gin.Context) {
	var filter repository.UserFilter

	searchQuery := c.Query("search")
	if searchQuery != "" {
		filter.Search = &searchQuery
	}

	limitStr := c.DefaultQuery("limit", "20") // 20 по умолчанию

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 0 {
		h.log.Warn(
			"Некорректный параметр limit в query",
			slog.String("limit_value", limitStr),
			slog.Any("error", err),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректный параметр limit"})
		return
	}
	filter.Limit = limit

	cursorStr := c.DefaultQuery("cursor", "0")
	cursor, err := strconv.ParseInt(cursorStr, 10, 64)
	if err != nil || cursor < 0 {
		h.log.Warn("Некорректный параметр cursor", slog.String("cursor_value", cursorStr), slog.Any("error", err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректный параметр cursor"})
		return
	}
	filter.Cursor = cursor

	result, err := h.userService.ListUsers(c.Request.Context(), filter)
	if err != nil {
		h.log.Error(
			"Необработанная ошибка из UserService при получении списка пользователей",
			slog.Any("filter", filter),
			slog.Any("error", err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Внутренняя ошибка сервера"})
		return
	}

	responses := make([]UserResponse, 0, len(result.Users))
	for _, user := range result.Users {
		responses = append(responses, UserResponse{
			ID:        user.ID,
			FirstName: user.FirstName,
			LastName:  user.LastName,
			Email:     user.Email,
			Role:      string(user.Role),
			Status:    string(user.Status),
			CreatedAt: user.CreatedAt,
		})
	}

	c.JSON(http.StatusOK, ListUsersResponse{
		Data:       responses,
		NextCursor: result.NextCursor,
		HasMore:    result.HasMore,
	})
}

// GetUserByID godoc
// @Summary Получить информацию о пользователе по ID
// @Description Возвращает полную информацию о пользователе, включая данные из profile-service.
// @Tags users
// @Produce  json
// @Param   id   path      int  true "ID пользователя"
// @Success 200 {object} UserResponse "Информация о пользователе"
// @Failure 400 {object} object{error=string} "Некорректный ID"
// @Failure 401 {object} object{error=string} "Ошибка аутентификации"
// @Failure 404 {object} object{error=string} "Пользователь не найден"
// @Failure 500 {object} object{error=string} "Внутренняя ошибка сервера"
// @Security ApiKeyAuth
// @Router /users/{id} [get]
func (h *UserHandler) GetUserByID(c *gin.Context) {
	idStr := c.Param("id")
	userID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "некорректный ID пользователя"})
		return
	}

	user, err := h.userService.GetUserByID(c.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "пользователь не найден"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "внутренняя ошибка сервера"})
		return
	}

	response := UserResponse{
		ID:        user.ID,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		AvatarURL: user.AvatarURL,
		Email:     user.Email,
		Role:      string(user.Role),
		Status:    string(user.Status),
		CreatedAt: user.CreatedAt,
	}
	c.JSON(http.StatusOK, response)
}

// BatchGetProfileIDs godoc
// @Summary Получить ID профилей для списка ID пользователей
// @Description Принимает список ID пользователей и возвращает мапу [userID -> profileID].
// @Tags users
// @Accept  json
// @Produce  json
// @Param   request body handler.BatchGetProfilesRequest true "Список ID пользователей"
// @Success 200 {object} handler.BatchGetProfilesResponse "Мапа с ID профилей"
// @Failure 400 {object} object{error=string} "Некорректные входные данные"
// @Failure 500 {object} object{error=string} "Внутренняя ошибка сервера"
// @Security ApiKeyAuth
// @Router /users/batch-get-profiles [post]
func (h *UserHandler) BatchGetProfileIDs(c *gin.Context) {
	var req BatchGetProfilesRequest

	// 1. Парсим и валидируем тело JSON-запроса
	if err := c.ShouldBindJSON(&req); err != nil {
		h.log.Warn("Ошибка парсинга JSON в BatchGetProfileIDs", slog.Any("error", err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректные входные данные", "details": err.Error()})
		return
	}

	if len(req.UserIDs) == 0 {
		c.JSON(http.StatusOK, BatchGetProfilesResponse{
			Profiles: make(map[string]int64),
		})
		return
	}

	profileIDMap, err := h.userService.GetProfileIDsForUsers(c.Request.Context(), req.UserIDs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Внутренняя ошибка сервера"})
		return
	}

	responseMap := make(map[string]int64, len(profileIDMap))
	for userID, profileID := range profileIDMap {
		responseMap[strconv.FormatInt(userID, 10)] = profileID
	}

	c.JSON(http.StatusOK, BatchGetProfilesResponse{
		Profiles: responseMap,
	})
}

// UpdateUserRole godoc
// @Summary Изменить роль пользователя
// @Description Изменяет роль указанного пользователя. Доступно только администраторам.
// @Tags users
// @Accept   json
// @Produce  json
// @Param   id   path      int                       true "ID пользователя"
// @Param   role body      handler.UpdateUserRoleRequest true "Новая роль"
// @Success 200  {object}  handler.UserResponse      "Пользователь успешно обновлен"
// @Failure 400  {object}  object{error=string}      "Некорректные входные данные или ID"
// @Failure 401  {object}  object{error=string}      "Ошибка аутентификации"
// @Failure 403  {object}  object{error=string}      "Недостаточно прав"
// @Failure 404  {object}  object{error=string}      "Пользователь не найден"
// @Failure 500  {object}  object{error=string}      "Внутренняя ошибка сервера"
// @Security ApiKeyAuth
// @Router /users/{id}/role [put]
func (h *UserHandler) UpdateUserRole(c *gin.Context) {
	idStr := c.Param("id")
	userID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.log.Warn(
			"Некорректный ID пользователя в URL",
			slog.String("user_id_value", idStr),
			slog.Any("error", err),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректный ID пользователя"})
		return
	}

	var req UpdateUserRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.log.Warn(
			"Ошибка парсинга JSON-запроса при обновлении роли",
			slog.Int64("user_id", userID),
			slog.Any("error", err),
		)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректные входные данные", "details": err.Error()})
		return
	}

	user, err := h.userService.UpdateUserRole(c.Request.Context(), userID, req.Role)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Пользователь не найден"})
			return
		}
		if errors.Is(err, service.ErrRoleNotSupported) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		h.log.Error(
			"Необработанная ошибка из UserService при обновлении роли",
			slog.Int64("user_id", userID),
			slog.String("new_role", req.Role),
			slog.Any("error", err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Внутренняя ошибка сервера"})
		return
	}

	response := UserResponse{
		ID: user.ID,
		// ProfileId: user.ProfileId,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Email:     user.Email,
		Role:      string(user.Role),
		Status:    string(user.Status),
		CreatedAt: user.CreatedAt,
	}

	h.log.Info(
		"Роль пользователя успешно обновлена",
		slog.Int64("user_id", user.ID),
		slog.String("new_role", string(user.Role)),
	)

	c.JSON(http.StatusOK, response)
}
