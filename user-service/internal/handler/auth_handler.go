package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/repository"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/service"
)

// AuthHandler отвечает за обработку запросов аутентификации.
type AuthHandler struct {
	log         *slog.Logger
	authService service.AuthServiceProvider
}

// NewAuthHandler создает новый экземпляр AuthHandler.
func NewAuthHandler(log *slog.Logger, authService service.AuthServiceProvider) *AuthHandler {
	return &AuthHandler{
		log:         log,
		authService: authService,
	}
}

// SetPassword godoc
// @Summary Установить пароль для нового пользователя
// @Description Устанавливает пароль для пользователя, который перешел по ссылке из email. Этот эндпоинт не требует аутентификации.
// @Tags auth
// @Accept   json
// @Produce  json
// @Param   credentials body handler.SetPasswordRequest true "Токен и новый пароль"
// @Success 200 {object} object{message=string} "Пароль успешно установлен"
// @Failure 400 {object} object{error=string} "Некорректные входные данные или слабый пароль"
// @Failure 401 {object} object{error=string} "Невалидный или просроченный токен"
// @Failure 404 {object} object{error=string} "Пользователь не найден"
// @Failure 409 {object} object{error=string} "Аккаунт пользователя уже подтвержден"
// @Failure 500 {object} object{error=string} "Внутренняя ошибка сервера"
// @Router /auth/set-password [post]
func (h *AuthHandler) SetPassword(c *gin.Context) {
	var req SetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.log.Warn("Ошибка парсинга JSON-запроса при установке пароля", slog.Any("error", err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректные входные данные"})
		return
	}

	err := h.authService.SetPassword(c.Request.Context(), req.Token, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidToken):
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		case errors.Is(err, service.ErrWeakPassword):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case errors.Is(err, repository.ErrNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": "Пользователь не найден"})
		case errors.Is(err, service.ErrUserAlreadyConfirmed):
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		default:
			h.log.Error(
				"Необработанная ошибка из AuthService при установке пароля",
				slog.Any("error", err),
			)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Внутренняя ошибка сервера"})
		}
		return
	}

	h.log.Info("Пароль для пользователя был успешно установлен")

	c.JSON(http.StatusOK, gin.H{"message": "Ваш аккаунт успешно подтвержден"})
}

// Login godoc
// @Summary Аутентификация пользователя (логин)
// @Description Аутентифицирует пользователя по email и паролю и возвращает JWT access токен.
// @Tags auth
// @Accept   json
// @Produce  json
// @Param   credentials body handler.LoginRequest true "Учетные данные для входа"
// @Success 200 {object} handler.LoginResponse "Успешная аутентификация"
// @Failure 400 {object} object{error=string} "Некорректные входные данные"
// @Failure 401 {object} object{error=string} "Неверные учетные данные"
// @Failure 403 {object} object{error=string} "Аккаунт не подтвержден"
// @Failure 500 {object} object{error=string} "Внутренняя ошибка сервера"
// @Router /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.log.Warn("Ошибка парсинга JSON-запроса при входе в систему", slog.Any("error", err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректные входные данные"})
		return
	}

	token, err := h.authService.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidCredentials):
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		case errors.Is(err, service.ErrAccountNotConfirmed):
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		default:
			h.log.Error(
				"Необработанная ошибка из AuthService при входе в систему",
				slog.String("email", req.Email),
				slog.Any("error", err),
			)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Внутренняя ошибка сервера"})
		}
		return
	}

	h.log.Info("Пользователь успешно вошел в систему", slog.String("email", req.Email))

	c.JSON(http.StatusOK, LoginResponse{Token: token})
}
