package service

import (
	"fmt"
	"net/smtp"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/pkg/config"
)

// NotificationService отвечает за отправку уведомлений (например, email).
type NotificationService struct {
	smtpConfig  config.SMTPConfig
	frontendURL string
}

// NewNotificationService создает новый экземпляр NotificationService.
func NewNotificationService(smtpConfig config.SMTPConfig, frontendURL string) *NotificationService {
	return &NotificationService{
		smtpConfig:  smtpConfig,
		frontendURL: frontendURL,
	}
}

// SendSetPasswordEmail отправляет пользователю email со ссылкой для установки пароля.
func (s *NotificationService) SendSetPasswordEmail(toEmail, token string) error {
	link := fmt.Sprintf("%s/set-password?token=%s", s.frontendURL, token)

	subject := "Завершение регистрации в системе"
	body := fmt.Sprintf(
		"Здравствуйте!\n\nВы были зарегистрированы в системе. Для завершения регистрации и установки пароля, пожалуйста, перейдите по ссылке:\n%s\n\nСсылка действительна в течение 24 часов.",
		link,
	)

	msg := []byte("To: " + toEmail + "\r\n" +
		"From: " + s.smtpConfig.Sender + "\r\n" +
		"Subject: " + subject + "\r\n" +
		"\r\n" +
		body + "\r\n")

	addr := fmt.Sprintf("%s:%s", s.smtpConfig.Host, s.smtpConfig.Port)
	err := smtp.SendMail(addr, nil, s.smtpConfig.Sender, []string{toEmail}, msg)

	if err != nil {
		return fmt.Errorf("не удалось отправить email: %w", err)
	}

	return nil
}
