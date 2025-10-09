package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/go-auth-service/internal/models"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/go-auth-service/internal/storage"
)

// AdminHandler отвечает за обработку запросов, связанных с администрированием
type AdminHandler struct {
	userStore storage.UserStore
}

// NewAdminHandler создает новый AdminHandler
func NewAdminHandler(userStore storage.UserStore) *AdminHandler {
	return &AdminHandler{
		userStore: userStore,
	}
}

// CreateUserPayload теперь содержит только email и role.
type CreateUserPayload struct {
	Email string `json:"email" binding:"required,email"`
	Role  string `json:"role" binding:"required"`
}

func (h *AdminHandler) CreateUser(c *gin.Context) {
	var payload CreateUserPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректные входные данные: " + err.Error()})
		return
	}

	user := models.AuthUser{
		Email: payload.Email,
		Role:  payload.Role,
	}

	createdUser, err := h.userStore.CreateUser(c.Request.Context(), user)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			c.JSON(http.StatusConflict, gin.H{"error": "Данный Email уже зарегистрирован в системе"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Неизвестная ошибка при создании пользователя"})
		return
	}

	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось сгенерировать токен"})
		return
	}
	token := hex.EncodeToString(tokenBytes)

	expiresAt := time.Now().Add(24 * time.Hour)

	if err := h.userStore.StorePasswordSetupToken(c.Request.Context(), token, createdUser.ID, expiresAt); err != nil {
		// TODO: здесь нужна логика отката создания пользователя, если токен не сохранился
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось сохранить токен для установки пароля"})
		return
	}

	// ВМЕСТО ОТПРАВКИ EMAIL, МЫ ПОКА ПРОСТО ВЕРНЕМ ТОКЕН В ОТВЕТЕ ДЛЯ ТЕСТИРОВАНИЯ
	// Это позволит нам легко скопировать его и использовать на следующем шаге.
	log.Printf("Generated setup token for user %s: %s", createdUser.Email, token)

	c.JSON(http.StatusCreated, gin.H{
		"message":     "Учетная запись создана. Отправьте пользователю токен для установки пароля.",
		"user":        createdUser,
		"setup_token": token, // Временно возвращаем токен для удобства разработки
	})
}
