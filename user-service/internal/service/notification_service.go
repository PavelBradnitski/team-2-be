package service

import (
	"fmt"
	"log/slog"
	"net/smtp"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/pkg/config"
	"go.uber.org/fx"
)

type smtpSendMailFunc func(addr string, a smtp.Auth, from string, to []string, msg []byte) error

type NotificationServiceParams struct {
	fx.In

	Log         *slog.Logger
	SMTPConfig  config.SMTPConfig
	FrontendURL string `name:"frontendURL"`
}

type NotificationServiceProvider interface {
	SendSetPasswordEmail(toEmail, token string) error
}

// NotificationService отвечает за отправку уведомлений (например, email).
type NotificationService struct {
	log         *slog.Logger
	smtpConfig  config.SMTPConfig
	frontendURL string
	sendMailFn  smtpSendMailFunc
}

// NewNotificationService создает новый экземпляр NotificationService.
func NewNotificationService(params NotificationServiceParams) *NotificationService {
	return &NotificationService{
		log:         params.Log,
		smtpConfig:  params.SMTPConfig,
		frontendURL: params.FrontendURL,
		sendMailFn:  smtp.SendMail,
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

	s.log.Info(
		"Попытка отправки email для установки пароля",
		slog.String("recipient", toEmail),
		slog.String("smtp_host", s.smtpConfig.Host),
	)

	err := s.sendMailFn(addr, nil, s.smtpConfig.Sender, []string{toEmail}, msg)

	if err != nil {
		s.log.Error(
			"Не удалось отправить email через SMTP",
			slog.String("recipient", toEmail),
			slog.String("smtp_host", s.smtpConfig.Host),
			slog.Any("error", err),
		)
		return fmt.Errorf("не удалось отправить email: %w", err)
	}

	s.log.Info(
		"Email для установки пароля успешно отправлен",
		slog.String("recipient", toEmail),
	)

	return nil
}
