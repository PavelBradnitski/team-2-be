package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/clients"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/handler"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/repository"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/service"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/pkg/config"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/pkg/logger"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/pkg/migrations"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/pkg/postgres"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"

	"github.com/gin-gonic/gin"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

// @title Document Service API
// @version 1.0
// @description This is a service for managing documents.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8082
// @BasePath /api
func main() {
	app := fx.New(
		// --- Провайдеры (Provide) ---
		// Объединяем все конструкторы в один вызов fx.Provide
		fx.Provide(
			// --- Базовые компоненты ---
			config.LoadConfig,
			func(cfg *config.Config) *slog.Logger {
				return logger.New(cfg.Env)
			},
			func(cfg *config.Config) config.PostgresConfig {
				return cfg.Postgres
			},

			// --- Клиенты для внешних сервисов ---
			func(cfg *config.Config) clients.FileStorageClient {
				return clients.NewHTTPFileStorageClient(cfg.FileStorageServiceURL)
			},
			func(cfg *config.Config) clients.InteractionClient {
				return clients.NewHTTPInteractionClient(cfg.InteractionServiceURL)
			},
			func(cfg *config.Config) clients.ProfileClient {
				return clients.NewHTTPProfileClient(cfg.ProfileServiceURL)
			},
			func(cfg *config.Config) clients.CategoryClient {
				return clients.NewHTTPCategoryClient(cfg.CategoryServiceURL)
			},

			// --- Компоненты приложения по слоям ---
			postgres.NewPostgresDB,
			fx.Annotate(
				repository.NewPostgresRepository,
				fx.As(new(repository.DocumentRepository)),
			),
			service.NewDocumentService,
			func(cfg *config.Config, s *service.DocumentService, log *slog.Logger) *handler.Handler {
				return handler.NewHandler(s, cfg.JWTSecret, log)
			},
			handler.NewRouter,
		),

		// --- Логирование самого Fx ---
		fx.WithLogger(func(log *slog.Logger) fxevent.Logger {
			return &fxevent.SlogLogger{Logger: log}
		}),

		// --- Потребители (Invoke) ---
		fx.Invoke(invokeMigrations),
		fx.Invoke(runServer),
	)

	app.Run()
}

// invokeMigrations - функция, которую Fx вызовет при старте для применения миграций.
func invokeMigrations(log *slog.Logger, cfg config.PostgresConfig) {
	if err := migrations.Apply(log, cfg); err != nil {
		log.Error("Ошибка применения миграций", slog.Any("error", err))
		panic(err)
	}
}

// runServer регистрирует хуки жизненного цикла для запуска и остановки HTTP-сервера.
func runServer(lc fx.Lifecycle, router *gin.Engine, logger *slog.Logger, cfg *config.Config) {
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", cfg.AppPort),
		Handler: router,
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			logger.Info("Server is starting", slog.String("port", cfg.AppPort))
			go func() {
				if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
					logger.Error("Failed to start server", slog.Any("error", err))
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			logger.Info("Server is stopping")
			return srv.Shutdown(ctx)
		},
	})
}
