package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/internal/handler"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/internal/repository"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/internal/service"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/pkg/config"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/pkg/logger"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/pkg/migrations"
	pkgminio "gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/pkg/minio"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/pkg/postgres"
)

// @title Profile Service API
// @version 1.0
// @description This is an API for managing user profiles.
// @description It allows creating, retrieving, updating profiles and managing profile photos.

// @host localhost:8084
// @BasePath /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and a JWT token.
func main() {
	app := fx.New(
		fx.Provide(
			config.LoadConfig,
			func(cfg *config.Config) *slog.Logger {
				return logger.New(cfg.Env)
			},
			func(cfg *config.Config, lc fx.Lifecycle) (*pgxpool.Pool, error) {
				pool, err := postgres.NewPostgresDB(cfg.Postgres)
				if err != nil {
					return nil, err
				}
				lc.Append(fx.Hook{
					OnStop: func(ctx context.Context) error {
						pool.Close()
						return nil
					},
				})
				return pool, nil
			},
			func(cfg *config.Config) config.PostgresConfig {
				return cfg.Postgres
			},
			func(cfg *config.Config) config.MinioConfig {
				return cfg.Minio
			},
			func(cfg config.MinioConfig) (service.ObjectStorage, error) {
				return pkgminio.NewClient(cfg)
			},
			func(pool *pgxpool.Pool, logger *slog.Logger) repository.ProfileRepository {
				return repository.NewPostgresProfileRepository(pool, logger)
			},
			service.NewProfileService,
			func(service *service.ProfileService, logger *slog.Logger, cfg *config.Config) *handler.Handler {
				return handler.NewHandler(service, logger, cfg.JWTSecret)
			},
			handler.NewRouter,
		),
		fx.Invoke(applyMigrations),
		fx.Invoke(prepareMinioBucket),
		fx.Invoke(runServer),
		fx.WithLogger(func(log *slog.Logger) fxevent.Logger { return &fxevent.SlogLogger{Logger: log} }),
	)

	app.Run()
}

func applyMigrations(log *slog.Logger, cfg config.PostgresConfig) error {
	return migrations.Apply(log, cfg)
}

func prepareMinioBucket(lc fx.Lifecycle, service *service.ProfileService) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			return service.EnsureMinioSetup(ctx)
		},
	})
}

func runServer(lc fx.Lifecycle, router *gin.Engine, cfg *config.Config, log *slog.Logger) {
	server := &http.Server{
		Addr:    fmt.Sprintf(":%s", cfg.AppPort),
		Handler: router,
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			log.Info("profile service starting", slog.String("port", cfg.AppPort))
			go func() {
				if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
					log.Error("profile service failed", slog.Any("error", err))
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			log.Info("profile service stopping")
			return server.Shutdown(ctx)
		},
	})
}
