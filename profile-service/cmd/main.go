package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/minio/minio-go/v7"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/internal/client"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/internal/handler"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/internal/repository"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/internal/service"
	pkgminio "gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/internal/storage"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/pkg/config"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/pkg/logger"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/pkg/migrations"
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
			func(cfg config.MinioConfig, log *slog.Logger) (service.ObjectStorage, error) {
				return pkgminio.NewClient(cfg, log)
			},
			func(pool *pgxpool.Pool, logger *slog.Logger) repository.ProfileRepository {
				return repository.NewPostgresProfileRepository(pool, logger)
			},
			func(cfg *config.Config) service.UserServiceClient {
				return client.NewUserServiceClient(cfg.UserServiceURL)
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

// prepareMinioBucket теперь зависит от интерфейса ObjectStorage, а не от сервиса.
// Это более правильно с точки зрения разделения ответственности.
func prepareMinioBucket(lc fx.Lifecycle, storage service.ObjectStorage, cfg config.MinioConfig, log *slog.Logger) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			// Используем методы нашего интерфейса
			exists, err := storage.BucketExists(ctx, cfg.Bucket)
			if err != nil {
				log.Error("ошибка проверки существования бакета", "bucket", cfg.Bucket, "error", err)
				return fmt.Errorf("failed to check bucket existence: %w", err)
			}
			if !exists {
				log.Info("бакет не найден, создаем новый", "bucket", cfg.Bucket)
				err = storage.MakeBucket(ctx, cfg.Bucket, minio.MakeBucketOptions{})
				if err != nil {
					log.Error("ошибка создания бакета", "bucket", cfg.Bucket, "error", err)
					return fmt.Errorf("failed to create bucket: %w", err)
				}
				log.Info("бакет успешно создан", "bucket", cfg.Bucket)

			} else {
				log.Info("бакет уже существует, создание не требуется", "bucket", cfg.Bucket)
			}

			return nil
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
