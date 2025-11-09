package service

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"golang.org/x/crypto/bcrypt"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/models"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/repository"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/pkg/config"
)

// --- СТРУКТУРА ТЕСТОВОГО СЬЮТА ---

type AuthServiceTestSuite struct {
	suite.Suite
	service              *AuthService
	mockRepo             *MockUserRepository
	mockRefreshTokenRepo *MockRefreshTokenRepository
	testLogger           *slog.Logger
}

func (s *AuthServiceTestSuite) SetupTest() {
	s.mockRepo = new(MockUserRepository)
	s.mockRefreshTokenRepo = new(MockRefreshTokenRepository)
	s.testLogger = slog.New(slog.NewTextHandler(io.Discard, nil))
	testAppConfig := config.AppConfig{
		AccessTokenTTL:      15 * time.Minute,
		RefreshTokenTTL:     30 * 24 * time.Hour,
		SetPasswordTokenTTL: 24 * time.Hour,
	}
	// Создаем сервис с моком репозитория и тестовым JWT-секретом
	s.service = NewAuthService(AuthServiceParams{
		Log:              s.testLogger,
		Repo:             s.mockRepo,
		RefreshTokenRepo: s.mockRefreshTokenRepo,
		JWTSecret:        "test-secret",
		Config:           testAppConfig,
	})
}

func TestAuthServiceTestSuite(t *testing.T) {
	suite.Run(t, new(AuthServiceTestSuite))
}

// --- ТЕСТЫ ДЛЯ МЕТОДА SetPassword ---

func (s *AuthServiceTestSuite) TestSetPassword_Success() {
	userID := int64(1)
	password := "ValidPassword123"
	token, err := s.service.GenerateSetPasswordToken(userID)
	s.Require().NoError(err)

	userFromDB := &models.User{ID: userID, Status: models.StatusPendingConfirmation}

	s.mockRepo.On("FindByID", mock.Anything, userID).Return(userFromDB, nil)
	s.mockRepo.On("Update", mock.Anything, mock.AnythingOfType("*models.User")).Return(nil)

	err = s.service.SetPassword(context.Background(), token, password)

	s.NoError(err)
	s.mockRepo.AssertExpectations(s.T())
	s.mockRepo.AssertCalled(s.T(), "Update", mock.Anything, mock.MatchedBy(func(u *models.User) bool {
		return u.ID == userID &&
			u.Status == models.StatusConfirmed &&
			bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)) == nil
	}))
}

func (s *AuthServiceTestSuite) TestSetPassword_UserNotFound() {
	token, err := s.service.GenerateSetPasswordToken(999)
	s.Require().NoError(err)

	s.mockRepo.On("FindByID", mock.Anything, int64(999)).Return(nil, repository.ErrNotFound)

	err = s.service.SetPassword(context.Background(), token, "ValidPassword123")

	s.Error(err)
	s.ErrorIs(err, repository.ErrNotFound)
	s.mockRepo.AssertExpectations(s.T())
	s.mockRepo.AssertNotCalled(s.T(), "Update", mock.Anything, mock.Anything)
}

func (s *AuthServiceTestSuite) TestSetPassword_UserAlreadyConfirmed() {
	userID := int64(1)
	token, err := s.service.GenerateSetPasswordToken(userID)
	s.Require().NoError(err)

	userFromDB := &models.User{
		ID:     userID,
		Status: models.StatusConfirmed, // Пользователь уже подтвержден
	}

	s.mockRepo.On("FindByID", mock.Anything, userID).Return(userFromDB, nil)

	err = s.service.SetPassword(context.Background(), token, "ValidPassword123")

	s.Error(err)
	s.ErrorIs(err, ErrUserAlreadyConfirmed)
	s.mockRepo.AssertExpectations(s.T())
}

func (s *AuthServiceTestSuite) TestSetPassword_WeakPassword() {
	token, err := s.service.GenerateSetPasswordToken(1)
	s.Require().NoError(err)

	err = s.service.SetPassword(context.Background(), token, "123") // Слишком короткий пароль

	s.Error(err)
	s.ErrorIs(err, ErrWeakPassword)
	s.mockRepo.AssertNotCalled(s.T(), "FindByID", mock.Anything, mock.Anything)
}

// --- ТЕСТЫ ДЛЯ МЕТОДА Login ---

func (s *AuthServiceTestSuite) TestLogin_Success() {
	email := "test@example.com"
	password := "ValidPassword123"
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	s.Require().NoError(err)

	userFromDB := &models.User{
		ID:           1,
		Email:        email,
		PasswordHash: string(hashedPassword),
		Status:       models.StatusConfirmed,
		Role:         "specialist",
	}

	s.mockRepo.On("FindByEmail", mock.Anything, email).Return(userFromDB, nil)
	s.mockRefreshTokenRepo.On("Create", mock.Anything, mock.AnythingOfType("*models.RefreshToken")).Return(nil)
	accessToken, refreshToken, err := s.service.Login(context.Background(), email, password)

	s.NoError(err)
	s.NotEmpty(accessToken)
	s.NotEmpty(refreshToken)
	s.mockRepo.AssertExpectations(s.T())

	s.mockRefreshTokenRepo.AssertExpectations(s.T())
}

func (s *AuthServiceTestSuite) TestLogin_InvalidCredentials_UserNotFound() {
	email := "notfound@example.com"
	password := "somepassword"

	s.mockRepo.On("FindByEmail", mock.Anything, email).Return(nil, repository.ErrNotFound)

	token, _, err := s.service.Login(context.Background(), email, password)

	s.Empty(token)
	s.Error(err)
	s.ErrorIs(err, ErrInvalidCredentials)
	s.mockRepo.AssertExpectations(s.T())
}

func (s *AuthServiceTestSuite) TestLogin_InvalidCredentials_WrongPassword() {
	email := "test@example.com"
	password := "ValidPassword123"
	wrongPassword := "WrongPassword"
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	s.Require().NoError(err)

	userFromDB := &models.User{
		ID:           1,
		Email:        email,
		PasswordHash: string(hashedPassword),
		Status:       models.StatusConfirmed,
	}

	s.mockRepo.On("FindByEmail", mock.Anything, email).Return(userFromDB, nil)

	token, _, err := s.service.Login(context.Background(), email, wrongPassword)

	s.Empty(token)
	s.Error(err)
	s.ErrorIs(err, ErrInvalidCredentials)
	s.mockRepo.AssertExpectations(s.T())
}

func (s *AuthServiceTestSuite) TestLogin_AccountNotConfirmed() {
	email := "test@example.com"
	password := "ValidPassword123"
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	s.Require().NoError(err)

	userFromDB := &models.User{
		ID:           1,
		Email:        email,
		PasswordHash: string(hashedPassword),
		Status:       models.StatusPendingConfirmation, // Аккаунт не подтвержден
	}

	s.mockRepo.On("FindByEmail", mock.Anything, email).Return(userFromDB, nil)

	token, _, err := s.service.Login(context.Background(), email, password)

	s.Empty(token)
	s.Error(err)
	s.ErrorIs(err, ErrAccountNotConfirmed)
	s.mockRepo.AssertExpectations(s.T())
}

func (s *AuthServiceTestSuite) TestRefreshAccessToken_Success() {
	userID := int64(1)
	refreshTokenString, err := s.service.generateRefreshToken()
	s.Require().NoError(err)

	storedToken := &models.RefreshToken{
		ID:        100,
		UserID:    userID,
		TokenHash: hashToken(refreshTokenString),
		ExpiresAt: time.Now().Add(1 * time.Hour),
	}
	userFromDB := &models.User{ID: userID, Role: "admin"}

	s.mockRefreshTokenRepo.On("FindByToken", mock.Anything, refreshTokenString).Return(storedToken, nil)
	s.mockRefreshTokenRepo.On("Delete", mock.Anything, storedToken.ID).Return(nil)
	s.mockRepo.On("FindByID", mock.Anything, userID).Return(userFromDB, nil)
	s.mockRefreshTokenRepo.On("Create", mock.Anything, mock.AnythingOfType("*models.RefreshToken")).Return(nil)

	newAccessToken, newRefreshToken, err := s.service.RefreshAccessToken(context.Background(), refreshTokenString)

	s.NoError(err)
	s.NotEmpty(newAccessToken)
	s.NotEmpty(newRefreshToken)
	s.NotEqual(refreshTokenString, newRefreshToken) // Проверяем, что токен действительно новый (ротация)
	s.mockRepo.AssertExpectations(s.T())
	s.mockRefreshTokenRepo.AssertExpectations(s.T())
}

func (s *AuthServiceTestSuite) TestRefreshAccessToken_TokenExpired() {
	refreshTokenString, _ := s.service.generateRefreshToken()
	storedToken := &models.RefreshToken{
		ExpiresAt: time.Now().Add(-1 * time.Minute), // Просроченный токен
	}
	s.mockRefreshTokenRepo.On("FindByToken", mock.Anything, refreshTokenString).Return(storedToken, nil)

	_, _, err := s.service.RefreshAccessToken(context.Background(), refreshTokenString)

	s.Error(err)
	s.ErrorIs(err, ErrInvalidToken)
	s.mockRefreshTokenRepo.AssertExpectations(s.T())
}

func (s *AuthServiceTestSuite) TestLogout_Success() {
	refreshTokenString, _ := s.service.generateRefreshToken()
	storedToken := &models.RefreshToken{ID: 100}
	s.mockRefreshTokenRepo.On("FindByToken", mock.Anything, refreshTokenString).Return(storedToken, nil)
	s.mockRefreshTokenRepo.On("Delete", mock.Anything, storedToken.ID).Return(nil)

	err := s.service.Logout(context.Background(), refreshTokenString)

	s.NoError(err)
	s.mockRefreshTokenRepo.AssertExpectations(s.T())
}
