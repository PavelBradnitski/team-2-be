package service

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"golang.org/x/crypto/bcrypt"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/models"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/repository"
)

// --- СТРУКТУРА ТЕСТОВОГО СЬЮТА ---

type AuthServiceTestSuite struct {
	suite.Suite
	service    *AuthService
	mockRepo   *MockUserRepository
	testLogger *slog.Logger
}

func (s *AuthServiceTestSuite) SetupTest() {
	s.mockRepo = new(MockUserRepository)
	s.testLogger = slog.New(slog.NewTextHandler(io.Discard, nil))

	// Создаем сервис с моком репозитория и тестовым JWT-секретом
	s.service = NewAuthService(AuthServiceParams{
		Log:       s.testLogger,
		Repo:      s.mockRepo,
		JWTSecret: "test-secret",
	})
}

func TestAuthServiceTestSuite(t *testing.T) {
	suite.Run(t, new(AuthServiceTestSuite))
}

// --- ТЕСТЫ ДЛЯ МЕТОДА SetPassword ---

func (s *AuthServiceTestSuite) TestSetPassword_Success() {
	// Arrange
	userID := int64(1)
	password := "ValidPassword123"
	token, err := s.service.GenerateSetPasswordToken(userID)
	s.Require().NoError(err)

	userFromDB := &models.User{
		ID:     userID,
		Status: models.StatusPendingConfirmation,
	}

	s.mockRepo.On("FindByID", mock.Anything, userID).Return(userFromDB, nil)
	s.mockRepo.On("Update", mock.Anything, mock.AnythingOfType("*models.User")).Return(nil)

	// Act
	err = s.service.SetPassword(context.Background(), token, password)

	// Assert
	s.NoError(err)
	s.mockRepo.AssertExpectations(s.T())
	// Проверяем, что Update был вызван с пользователем, у которого теперь есть хэш и статус Confirmed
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

	token, err := s.service.Login(context.Background(), email, password)

	s.NoError(err)
	s.NotEmpty(token)
	s.mockRepo.AssertExpectations(s.T())
}

func (s *AuthServiceTestSuite) TestLogin_InvalidCredentials_UserNotFound() {
	email := "notfound@example.com"
	password := "somepassword"

	s.mockRepo.On("FindByEmail", mock.Anything, email).Return(nil, repository.ErrNotFound)

	token, err := s.service.Login(context.Background(), email, password)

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

	token, err := s.service.Login(context.Background(), email, wrongPassword)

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

	token, err := s.service.Login(context.Background(), email, password)

	s.Empty(token)
	s.Error(err)
	s.ErrorIs(err, ErrAccountNotConfirmed)
	s.mockRepo.AssertExpectations(s.T())
}
