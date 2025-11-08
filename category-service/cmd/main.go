package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/category-service/internal/handler"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/category-service/internal/repository"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/category-service/internal/service"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/category-service/pkg/config"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/category-service/pkg/logger"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/category-service/pkg/migrations"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/category-service/pkg/postgres"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
)

// @title Category Service API
// @version 1.0
// @description Service for managing categories.
// @host localhost:8085
// @BasePath /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and a JWT token.
func main() {
	app := fx.New(

		fx.Provide(
			config.LoadConfig,
			func(cfg *config.Config) string {
				return cfg.Env
			},
			logger.New,
			func(cfg *config.Config) config.PostgresConfig {
				return cfg.Postgres
			},

			postgres.NewPostgresDB,

			// --- Компоненты приложения по слоям ---
			fx.Annotate(
				repository.NewPostgresRepository,
				fx.As(new(repository.CategoryRepository)),
			),
			fx.Annotate(
				service.NewCategoryService,
				fx.As(new(service.ICategoryService)),
			),
			handler.NewHandler,
			handler.NewRouter,
		),

		fx.WithLogger(func(log *slog.Logger) fxevent.Logger {
			return &fxevent.SlogLogger{Logger: log}
		}),

		fx.Invoke(invokeMigrations),
		fx.Invoke(runServer),
	)

	app.Run()
}

func invokeMigrations(log *slog.Logger, cfg config.PostgresConfig) {
	if err := migrations.Apply(log, cfg); err != nil {
		log.Error("Failed to apply migrations", slog.Any("error", err))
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
			log.Info("Server is starting", slog.String("port", cfg.AppPort))
			go func() {
				if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
					log.Error("Failed to start server", slog.Any("error", err))
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			log.Info("Server is stopping")
			return srv.Shutdown(ctx)
		},
	})
}
