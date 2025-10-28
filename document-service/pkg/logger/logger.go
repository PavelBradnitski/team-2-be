package logger

import (
	"log/slog"
	"os"
)

const (
	EnvDev  = "dev"
	EnvProd = "prod"
)

// New создает и настраивает экземпляр slog.Logger в зависимости от окружения.
func New(env string) *slog.Logger {
	var log *slog.Logger

	switch env {
	case EnvProd:
		// Для продакшена используем JSON формат, который легко парсить системам сбора логов.
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}),
		)
	default:
		// Для разработки используем более читаемый текстовый формат.
		log = slog.New(
			slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
		)
	}

	return log
}
