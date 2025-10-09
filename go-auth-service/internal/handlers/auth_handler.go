package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/go-auth-service/internal/auth"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/go-auth-service/internal/storage"
)

type AuthHandler struct {
	userStore storage.UserStore
}

func NewAuthHandler(userStore storage.UserStore) *AuthHandler {
	return &AuthHandler{
		userStore: userStore,
	}
}

type LoginPayload struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var payload LoginPayload

	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректные входные данные: " + err.Error()})
		return
	}

	// Используем контекст из Gin для запроса в БД
	user, err := h.userStore.GetUserByEmail(c.Request.Context(), payload.Email)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Такой аккаунт не существует или введены неверные данные"})
		return
	}

	if !auth.CheckPasswordHash(payload.Password, user.PasswordHash) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Такой аккаунт не существует или введены неверные данные"})
		return
	}

	token, err := auth.GenerateJWT(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось сгенерировать токен"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": token})
}
