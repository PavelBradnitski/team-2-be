package service

import (
	"errors"
	"io"
	"log/slog"
	"net/smtp"
	"testing"

	"github.com/stretchr/testify/suite"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/pkg/config"
)

type NotificationServiceTestSuite struct {
	suite.Suite
	service    *NotificationService
	testLogger *slog.Logger
}

func (s *NotificationServiceTestSuite) SetupTest() {
	s.testLogger = slog.New(slog.NewTextHandler(io.Discard, nil))

	// Создаем сервис с тестовой конфигурацией
	testParams := NotificationServiceParams{
		Log: s.testLogger,
		SMTPConfig: config.SMTPConfig{
			Host:   "smtp.test.com",
			Port:   "587",
			Sender: "no-reply@test.com",
		},
		FrontendURL: "http://localhost:5173",
	}
	s.service = NewNotificationService(testParams)
}

func TestNotificationServiceTestSuite(t *testing.T) {
	suite.Run(t, new(NotificationServiceTestSuite))
}

func (s *NotificationServiceTestSuite) TestSendSetPasswordEmail_Success() {
	// --- Arrange ---
	toEmail := "user@example.com"
	token := "test-token-123"

	var capturedAddr, capturedFrom string
	var capturedTo []string
	var capturedMsg []byte

	s.service.sendMailFn = func(addr string, a smtp.Auth, from string, to []string, msg []byte) error {
		capturedAddr = addr
		capturedFrom = from
		capturedTo = to
		capturedMsg = msg
		return nil
	}

	// --- Act ---
	err := s.service.SendSetPasswordEmail(toEmail, token)

	// --- Assert ---
	s.NoError(err)
	// ... (остальные ассерты остаются без изменений) ...
	s.Equal("smtp.test.com:587", capturedAddr)
	s.Equal("no-reply@test.com", capturedFrom)
	s.Equal([]string{toEmail}, capturedTo)
	msgString := string(capturedMsg)
	expectedLink := "http://localhost:5173/set-password?token=test-token-123"
	s.Contains(msgString, "To: "+toEmail, "Тело письма должно содержать получателя")
	s.Contains(msgString, "From: no-reply@test.com", "Тело письма должно содержать отправителя")
	s.Contains(msgString, "Subject: Завершение регистрации в системе", "Тело письма должно содержать тему")
	s.Contains(msgString, expectedLink, "Тело письма должно содержать правильную ссылку")
}

func (s *NotificationServiceTestSuite) TestSendSetPasswordEmail_Failure() {
	// --- Arrange ---
	toEmail := "user@example.com"
	token := "test-token-123"
	expectedErr := errors.New("smtp server connection failed")

	// ИЗМЕНЕНО: Подменяем функцию в тестовом экземпляре
	s.service.sendMailFn = func(addr string, a smtp.Auth, from string, to []string, msg []byte) error {
		return expectedErr
	}

	// --- Act ---
	err := s.service.SendSetPasswordEmail(toEmail, token)

	// --- Assert ---
	s.Error(err)
	s.ErrorIs(err, expectedErr)
}
