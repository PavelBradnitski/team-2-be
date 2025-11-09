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
// @Description Аутентифицирует пользователя по email и паролю и возвращает пару JWT токенов (access и refresh).
// @Tags auth
// @Accept   json
// @Produce  json
// @Param   credentials body handler.LoginRequest true "Учетные данные для входа"
// @Success 200 {object} handler.LoginResponse "Успешная аутентификация, возвращает access и refresh токены" // ИЗМЕНЕНО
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

	accessToken, refreshToken, err := h.authService.Login(c.Request.Context(), req.Email, req.Password)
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

	c.JSON(http.StatusOK, LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	})
}

// Refresh godoc
// @Summary Обновление пары access и refresh токенов
// @Description Принимает валидный refresh токен и возвращает новую пару access и refresh токенов. Эта операция также инвалидирует (удаляет) использованный refresh токен (token rotation).
// @Tags auth
// @Accept   json
// @Produce  json
// @Param   token body handler.RefreshRequest true "Refresh токен для обновления"
// @Success 200 {object} handler.LoginResponse "Новая пара токенов"
// @Failure 400 {object} object{error=string} "Некорректные входные данные"
// @Failure 401 {object} object{error=string} "Невалидный, просроченный или уже использованный refresh токен"
// @Failure 500 {object} object{error=string} "Внутренняя ошибка сервера"
// @Router /auth/refresh [post]
func (h *AuthHandler) Refresh(c *gin.Context) {
	var req RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.log.Warn("Ошибка парсинга JSON в Refresh", slog.Any("error", err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректные входные данные"})
		return
	}

	newAccessToken, newRefreshToken, err := h.authService.RefreshAccessToken(c.Request.Context(), req.RefreshToken)
	if err != nil {
		if errors.Is(err, service.ErrInvalidToken) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}
		h.log.Error("Необработанная ошибка в RefreshAccessToken", slog.Any("error", err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Внутренняя ошибка сервера"})
		return
	}

	c.JSON(http.StatusOK, LoginResponse{
		AccessToken:  newAccessToken,
		RefreshToken: newRefreshToken,
	})
}

// Logout godoc
// @Summary Выход из системы (инвалидация refresh токена)
// @Description Принимает refresh токен и удаляет его из системы, предотвращая его дальнейшее использование для обновления сессии.
// @Tags auth
// @Accept   json
// @Produce  json
// @Param   token body handler.LogoutRequest true "Refresh токен для инвалидации"
// @Success 204 "Успешный выход, нет тела ответа"
// @Failure 400 {object} object{error=string} "Некорректные входные данные"
// @Failure 500 {object} object{error=string} "Внутренняя ошибка сервера"
// @Router /auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	var req LogoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.log.Warn("Ошибка парсинга JSON в Logout", slog.Any("error", err))
		c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректные входные данные"})
		return
	}

	err := h.authService.Logout(c.Request.Context(), req.RefreshToken)
	if err != nil {
		h.log.Error("Необработанная ошибка из AuthService при выходе из системы", slog.Any("error", err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Внутренняя ошибка сервера"})
		return
	}

	h.log.Info("Запрос на выход из системы успешно обработан")
	c.Status(http.StatusNoContent)
}
