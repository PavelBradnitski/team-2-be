package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/internal/handler"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/internal/repository"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/internal/service"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/internal/storage"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/pkg/config"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/pkg/logger"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/pkg/migrations"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/pkg/postgres"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
)

// @title File Storage Service API
// @version 1.0
// @description This is a service for uploading, downloading, and managing files.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.email support@example.com

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8081
// @BasePath /api/v1
func main() {
	app := fx.New(
		// --- Провайдеры (Provide) ---
		// Объединяем все в один вызов fx.Provide для чистоты
		fx.Provide(
			// Базовые компоненты
			config.Load,
			func(cfg *config.Config) *slog.Logger {
				return logger.New(cfg.Env)
			},

			func(cfg *config.Config) config.PostgresConfig {
				return cfg.Postgres
			},
			func(cfg *config.Config) config.MinioConfig {
				return cfg.Minio
			},

			// Компоненты инфраструктуры
			postgres.NewPostgresDB,
			func(log *slog.Logger, cfg *config.Config) (storage.FileStorage, error) {
				return storage.NewMinioClient(log, cfg)
			},

			// Слой данных
			func(log *slog.Logger, db *pgxpool.Pool) repository.FileRepository {
				return repository.NewPostgresFileRepository(log, db)
			},

			// Слой бизнес-логики
			service.NewFileService,

			// Слой API (хендлеры и роутер)
			handler.NewFileHandler,
			handler.NewRouter,
		),

		// --- ЛОГИРОВАНИЕ САМОГО FX ---
		fx.WithLogger(func(log *slog.Logger) fxevent.Logger {
			return &fxevent.SlogLogger{Logger: log}
		}),

		// --- Потребители (Invoke) ---
		fx.Invoke(invokeMigrations),
		fx.Invoke(runServer),
	)

	app.Run()
}

func invokeMigrations(log *slog.Logger, cfg config.PostgresConfig) {
	if err := migrations.Apply(log, cfg); err != nil {
		log.Error("Ошибка применения миграций", slog.Any("error", err))
		panic(err)
	}
}

// runServer регистрирует хуки для graceful start/stop HTTP-сервера.
func runServer(lc fx.Lifecycle, router *gin.Engine, log *slog.Logger, cfg *config.Config) {
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", cfg.ServerPort),
		Handler: router,
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			log.Info("Сервер запускается", slog.String("port", cfg.ServerPort))
			go func() {
				if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
					log.Error("Не удалось запустить сервер", slog.String("error", err.Error()))
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			log.Info("Сервер останавливается")
			return srv.Shutdown(ctx)
		},
	})
}
