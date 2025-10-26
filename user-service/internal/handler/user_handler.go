package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/repository"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/service"
)

// UserHandler инкапсулирует логику обработки HTTP-запросов для пользователей.
type UserHandler struct {
	userService *service.UserService
}

// NewUserHandler создает новый экземпляр UserHandler.
func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{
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

		log.Printf("Error %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Внутренняя ошибка сервера"})
		return
	}
	response := UserResponse{
		ID:        user.ID,
		ProfileId: user.ProfileId,
		// FirstName: user.FirstName,
		// LastName:  user.LastName,
		Email:     user.Email,
		Role:      string(user.Role),
		Status:    string(user.Status),
		CreatedAt: user.CreatedAt,
	}

	c.JSON(http.StatusCreated, response)
}

// ListUsers godoc
// @Summary Получить список пользователей
// @Description Возвращает список пользователей с возможностью поиска и пагинации. Доступно всем авторизованным пользователям.
// @Tags users
// @Produce  json
// @Param   search query string false "Строка для поиска по ID, имени, фамилии, email"
// @Param   limit  query int false "Количество записей на странице (по умолчанию 20)"
// @Param   offset query int false "Смещение для пагинации (по умолчанию 0)"
// @Success 200 {array} handler.UserResponse "Список пользователей"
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

	limitStr := c.DefaultQuery("limit", "20")  // 20 по умолчанию
	offsetStr := c.DefaultQuery("offset", "0") // 0 по умолчанию

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректный параметр limit"})
		return
	}
	filter.Limit = limit

	offset, err := strconv.Atoi(offsetStr)
	if err != nil || offset < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректный параметр offset"})
		return
	}
	filter.Offset = offset

	users, err := h.userService.ListUsers(c.Request.Context(), filter)
	if err != nil {
		log.Printf("Error %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Внутренняя ошибка сервера"})
		return
	}

	responses := make([]UserResponse, 0, len(users))
	for _, user := range users {
		responses = append(responses, UserResponse{
			ID:        user.ID,
			ProfileId: user.ProfileId,
			// FirstName: user.FirstName,
			// LastName:  user.LastName,
			Email:     user.Email,
			Role:      string(user.Role),
			Status:    string(user.Status),
			CreatedAt: user.CreatedAt,
		})
	}

	if responses == nil {
		responses = make([]UserResponse, 0)
	}

	c.JSON(http.StatusOK, responses)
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
		c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректный ID пользователя"})
		return
	}

	var req UpdateUserRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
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
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Внутренняя ошибка сервера"})
		return
	}

	response := UserResponse{
		ID:        user.ID,
		ProfileId: user.ProfileId,
		// FirstName: user.FirstName,
		// LastName:  user.LastName,
		Email:     user.Email,
		Role:      string(user.Role),
		Status:    string(user.Status),
		CreatedAt: user.CreatedAt,
	}
	c.JSON(http.StatusOK, response)
}
