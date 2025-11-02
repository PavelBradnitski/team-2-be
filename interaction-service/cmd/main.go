package main

import (
	"context"
	"fmt"

	"net/http"

	"log/slog"

	"github.com/gin-gonic/gin"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/interaction-service/internal/clients"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/interaction-service/internal/handler"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/interaction-service/internal/repository"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/interaction-service/internal/service"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/interaction-service/pkg/config"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/interaction-service/pkg/logger"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/interaction-service/pkg/migrations"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/interaction-service/pkg/postgres"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
)

// @title Interaction Service API
// @version 1.0
// @description This service handles user interactions with documents, such as likes, comments, and read statuses.
// @description Note: The 'Try it out' feature for authorized endpoints requires a JWT token.
// @description Prefix your token with 'Bearer ' (e.g., 'Bearer eyJhbGciOi...').

// @contact.name API Support
// @contact.url http://www.example.com/support
// @contact.email support@example.com

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8083
// @BasePath /

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization
// @description JWT authorization token. Example: "Bearer {token}"
func main() {
	app := fx.New(
		// --- Провайдеры (Provide) ---
		fx.Provide(
			// Базовые компоненты
			config.LoadConfig,
			func(cfg *config.Config) *slog.Logger {
				return logger.New(cfg.Env)
			},
			func(cfg *config.Config) config.PostgresConfig {
				return cfg.Postgres
			},
			func(cfg *config.Config) string {
				return cfg.JWTSecret
			},

			clients.NewProfileServiceClient,
			fx.Annotate(
				func(cfg *config.Config) string {
					return cfg.ProfileServiceURL
				},
				fx.ResultTags(`name:"baseURL"`),
			),

			// Компоненты инфраструктуры
			postgres.NewPostgresDB,

			// Слой данных
			// func(db *pgxpool.Pool, log *slog.Logger) repository.InteractionRepository {
			// 	return repository.NewPostgresRepository(db, log)
			// },
			repository.NewPostgresRepository,

			// Слой бизнес-логики
			service.NewInteractionService,

			// Слой API (хендлеры и роутер)
			handler.NewHandler,
			handler.NewRouter,
		),

		// --- Логирование самого FX ---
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

func runServer(lc fx.Lifecycle, router *gin.Engine, log *slog.Logger, cfg *config.Config) {
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", cfg.AppPort),
		Handler: router,
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			log.Info("Сервер запускается", slog.String("port", cfg.AppPort))
			go func() {
				if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
					log.Error("Не удалось запустить сервер", slog.Any("error", err))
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
