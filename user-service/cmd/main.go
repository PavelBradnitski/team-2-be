package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/clients"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/handler"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/repository"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/service"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/pkg/config"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/pkg/logger"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/pkg/migrations"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/pkg/postgres"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
)

// @title User Service API
// @version 1.0
// @description Это API для сервиса пользователей.
// @contact.name API Support
// @contact.email support@example.com
// @host localhost:8080
// @BasePath /api/v1
// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization
func main() {
	app := fx.New(
		// Базовые компоненты: конфиг и логгер
		fx.Provide(config.Load),
		fx.Provide(func(cfg *config.Config) *slog.Logger {
			return logger.New(cfg.App.Env)
		}),
		fx.Provide(func(cfg *config.Config) config.PostgresConfig {
			return cfg.DB
		}),
		fx.Provide(func(cfg *config.Config) config.SMTPConfig {
			return cfg.SMTP
		}),
		fx.Provide(
			fx.Annotate(
				func(cfg *config.Config) string {
					return cfg.App.FrontendURL + "/login"
				},
				fx.ResultTags(`name:"frontendURL"`), // Имя совпадает с тегом в NotificationServiceParams
			),
		),
		fx.Provide(
			fx.Annotate(
				func(cfg *config.Config) string {
					return cfg.App.JWTSecret
				},
				fx.ResultTags(`name:"jwtSecret"`), // Имя совпадает с тегом в AuthServiceParams
			),
		),
		fx.Provide(
			fx.Annotate(
				func(cfg *config.Config) string {
					return cfg.App.ProfileServiceURL
				},
				fx.ResultTags(`name:"baseURL"`),
			),
		),
		fx.Provide(func(cfg *config.Config) config.AppConfig {
			return cfg.App
		}),
		// Подключение к БД
		fx.Provide(postgres.NewPostgresDB),

		// Репозиторий
		fx.Provide(func(log *slog.Logger, db *pgxpool.Pool) repository.UserRepository {
			return repository.NewPostgresUserRepository(log, db)
		}),
		fx.Provide(
			fx.Annotate(
				repository.NewRefreshTokenRepository,
				fx.As(new(repository.RefreshTokenRepository)),
			),
		),

		// Сервисы
		fx.Provide(clients.NewProfileServiceClient),
		fx.Provide(
			fx.Annotate(
				service.NewAuthService,
				fx.As(new(service.AuthServiceProvider)),
			),
		),
		fx.Provide(
			fx.Annotate(
				service.NewNotificationService,
				fx.As(new(service.NotificationServiceProvider)),
			),
		),
		fx.Provide(
			fx.Annotate(
				service.NewUserService,
				fx.As(new(service.UserServiceProvider)),
			),
		),

		// Хендлеры
		fx.Provide(handler.NewUserHandler),
		fx.Provide(handler.NewAuthHandler),

		// Роутер
		fx.Provide(handler.SetupRouter),

		// --- ЛОГИРОВАНИЕ САМОГО FX ---
		fx.WithLogger(func(log *slog.Logger) fxevent.Logger {
			return &fxevent.SlogLogger{Logger: log}
		}),

		// --- ДЕЙСТВИЯ (Invokes) ---
		fx.Invoke(invokeMigrations),
		fx.Invoke(runServer),
	)

	app.Run()
}

func invokeMigrations(log *slog.Logger, cfg *config.Config) {
	if err := migrations.Apply(log, cfg.DB); err != nil {
		log.Error("Ошибка применения миграций", slog.Any("error", err))
		panic(err)
	}
}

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
