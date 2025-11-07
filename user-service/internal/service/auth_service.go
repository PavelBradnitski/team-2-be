package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/models"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/repository"
	"go.uber.org/fx"
	"golang.org/x/crypto/bcrypt"
)

// Добавляем новые кастомные ошибки
var (
	ErrInvalidToken         = errors.New("невалидный или просроченный токен")
	ErrWeakPassword         = errors.New("пароль не соответствует требованиям безопасности")
	ErrUserAlreadyConfirmed = errors.New("аккаунт пользователя уже подтвержден")
	ErrInvalidCredentials   = errors.New("такой аккаунт не существует или введены неверные данные")
	ErrAccountNotConfirmed  = errors.New("аккаунт не подтвержден")
)

// AuthClaims определяет кастомные поля для JWT.
type AuthClaims struct {
	UserID int64 `json:"user_id"`
	jwt.RegisteredClaims
}

type AuthServiceParams struct {
	fx.In // Обязательно для Fx

	Log       *slog.Logger
	Repo      repository.UserRepository
	JWTSecret string `name:"jwtSecret"` // Указываем имя для строки
}

// AuthServiceProvider определяет контракт для сервиса аутентификации.
type AuthServiceProvider interface {
	SetPassword(ctx context.Context, token, password string) error
	Login(ctx context.Context, email, password string) (string, error)
	GenerateSetPasswordToken(userID int64) (string, error)
	ValidateAccessToken(tokenString string) (*AuthClaims, error)
}

// Статическая проверка, что *AuthService удовлетворяет интерфейсу.
var _ AuthServiceProvider = (*AuthService)(nil)

// AuthService инкапсулирует логику аутентификации.
type AuthService struct {
	log       *slog.Logger
	repo      repository.UserRepository
	jwtSecret string
}

// NewAuthService создает новый экземпляр AuthService.
func NewAuthService(params AuthServiceParams) *AuthService {
	return &AuthService{
		log:       params.Log,
		repo:      params.Repo,
		jwtSecret: params.JWTSecret,
	}
}

// GenerateSetPasswordToken создает JWT, который дает пользователю право установить пароль.
// Срок жизни токена - 24 часа.
func (s *AuthService) GenerateSetPasswordToken(userID int64) (string, error) {
	claims := AuthClaims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   "set_password", // Указываем назначение токена
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedString, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		s.log.Error(
			"Не удалось подписать токен установки пароля",
			slog.Int64("user_id", userID),
			slog.Any("error", err),
		)
		return "", fmt.Errorf("не удалось подписать токен: %w", err)
	}

	return signedString, nil
}

// HashPassword хеширует пароль с использованием bcrypt.
func (s *AuthService) HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		s.log.Error("Ошибка хеширования пароля", slog.Any("error", err))
		return "", err
	}
	return string(bytes), nil
}

// validatePassword проверяет пароль на соответствие требованиям (REG-2.1.3).
func (s *AuthService) validatePassword(password string) bool {
	if len(password) < 6 || len(password) > 30 {
		return false
	}
	hasDigit, _ := regexp.MatchString(`[0-9]`, password)
	hasLetter, _ := regexp.MatchString(`[a-zA-Z]`, password)
	hasOnlyAllowedChars, _ := regexp.MatchString(`^[a-zA-Z0-9!"#$%&'()*+,-./:;<=>?@\[\\\]^_{|}~]+$`, password)

	return hasDigit && hasLetter && hasOnlyAllowedChars
}

// ValidateSetPasswordToken проверяет токен и возвращает ID пользователя из него.
func (s *AuthService) ValidateSetPasswordToken(tokenString string) (int64, error) {
	token, err := jwt.ParseWithClaims(tokenString, &AuthClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("неожиданный метод подписи: %v", token.Header["alg"])
		}
		return []byte(s.jwtSecret), nil
	})

	if err != nil {
		return 0, ErrInvalidToken
	}

	if claims, ok := token.Claims.(*AuthClaims); ok && token.Valid {
		if claims.Subject != "set_password" {
			return 0, ErrInvalidToken
		}
		return claims.UserID, nil
	}

	return 0, ErrInvalidToken
}

// SetPassword устанавливает пароль для пользователя, валидируя токен.
func (s *AuthService) SetPassword(ctx context.Context, token, password string) error {
	userID, err := s.ValidateSetPasswordToken(token)
	if err != nil {
		s.log.Warn("Попытка установки пароля с невалидным токеном", slog.Any("error", err))
		return err
	}

	if !s.validatePassword(password) {
		return ErrWeakPassword
	}

	user, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return err
		}
		s.log.Error("Ошибка поиска пользователя по ID при установке пароля", slog.Int64("user_id", userID), slog.Any("error", err))
		return err
	}

	if user.Status == models.StatusConfirmed {
		return ErrUserAlreadyConfirmed
	}

	passwordHash, err := s.HashPassword(password)
	if err != nil {
		s.log.Error("Не удалось хешировать пароль для пользователя", slog.Int64("user_id", userID), slog.Any("error", err))
		return fmt.Errorf("не удалось хешировать пароль: %w", err)
	}

	user.PasswordHash = passwordHash
	user.Status = models.StatusConfirmed
	user.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, user); err != nil {
		s.log.Error("Не удалось обновить пользователя после установки пароля", slog.Int64("user_id", userID), slog.Any("error", err))
		return err
	}

	s.log.Info("Пароль для пользователя успешно установлен и аккаунт подтвержден", slog.Int64("user_id", userID))
	return nil
}

// GenerateAccessToken создает JWT для аутентифицированной сессии пользователя.
// Срок жизни - 72 часа.
func (s *AuthService) GenerateAccessToken(userID int64, userRole string) (string, error) {
	claims := AuthClaims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			Audience:  jwt.ClaimStrings{string(userRole)},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(72 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   "access_token",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedString, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return "", fmt.Errorf("не удалось подписать access токен: %w", err)
	}

	return signedString, nil
}

// Login проверяет учетные данные пользователя и возвращает access токен.
func (s *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	user, err := s.repo.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return "", ErrInvalidCredentials
		}
		s.log.Error("Ошибка поиска пользователя по email при входе", slog.String("email", email), slog.Any("error", err))
		return "", err
	}

	if user.Status != models.StatusConfirmed {
		s.log.Warn("Попытка входа в неподтвержденный аккаунт", slog.String("email", email), slog.Int64("user_id", user.ID))
		return "", ErrAccountNotConfirmed
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		s.log.Info("Неудачная попытка входа в систему", slog.String("email", email), slog.Int64("user_id", user.ID))
		return "", ErrInvalidCredentials
	}

	s.log.Info("Пользователь успешно аутентифицирован", slog.Int64("user_id", user.ID), slog.String("email", email))

	return s.GenerateAccessToken(user.ID, string(user.Role))
}

// ValidateAccessToken проверяет access токен и возвращает claims из него.
func (s *AuthService) ValidateAccessToken(tokenString string) (*AuthClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &AuthClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("неожиданный метод подписи: %v", token.Header["alg"])
		}
		return []byte(s.jwtSecret), nil
	})

	if err != nil {
		return nil, ErrInvalidToken
	}

	if claims, ok := token.Claims.(*AuthClaims); ok && token.Valid {
		if claims.Subject != "access_token" {
			return nil, ErrInvalidToken
		}
		return claims, nil
	}

	return nil, ErrInvalidToken
}
