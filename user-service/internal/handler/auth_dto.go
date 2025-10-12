package handler

// SetPasswordRequest определяет тело запроса для установки пароля.
type SetPasswordRequest struct {
	Token    string `json:"token" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginRequest определяет тело запроса для входа в систему.
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse определяет тело ответа при успешном входе.
type LoginResponse struct {
	Token string `json:"token"`
}
