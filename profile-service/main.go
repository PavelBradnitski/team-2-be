package main

import (
	"context"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/api"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/db"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/storage"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/joho/godotenv"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

func main() {
	// Загружаем переменные окружения из .env файла.
	err := godotenv.Load()
	if err != nil {
		log.Println("Внимание! Не удалось загрузить env-файл.")
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("Критическая ошибка: переменная окружения DATABASE_URL не установлена!")
	}

	// Применяем миграции БД при старте.
	log.Println("Запуск миграций базы данных...")
	migrationURL := strings.Replace(dbURL, "postgres://", "pgx5://", 1)
	m, err := migrate.New("file://db/migrations", migrationURL)
	if err != nil {
		log.Fatalf("Ошибка подготовки миграций: %v", err)
	}
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		log.Fatalf("Ошибка применения миграций: %v", err)
	}
	log.Println("Миграции успешно применены.")

	// Инициализируем клиент MinIO.
	endpoint := os.Getenv("MINIO_ENDPOINT")
	accessKeyID := os.Getenv("MINIO_ACCESS_KEY_ID")
	secretAccessKey := os.Getenv("MINIO_SECRET_ACCESS_KEY")
	useSSLStr := os.Getenv("MINIO_USE_SSL")
	useSSL, _ := strconv.ParseBool(useSSLStr)

	minioClient, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKeyID, secretAccessKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		log.Fatalf("Ошибка инициализации MinIO клиента: %v", err)
	}

	// Проверяем/создаем bucket в MinIO.
	bucketName := os.Getenv("MINIO_BUCKET_NAME")
	ctx := context.Background()
	exists, err := minioClient.BucketExists(ctx, bucketName)
	if err != nil {
		log.Fatalf("Ошибка проверки bucket'а в MinIO: %v", err)
	}
	if !exists {
		err = minioClient.MakeBucket(ctx, bucketName, minio.MakeBucketOptions{})
		if err != nil {
			log.Fatalf("Ошибка создания bucket'а в MinIO: %v", err)
		}
		log.Printf("Bucket '%s' успешно создан в MinIO.", bucketName)

		policy := `{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Principal":{"AWS":["*"]},"Action":["s3:GetObject"],"Resource":["arn:aws:s3:::` + bucketName + `/*"]}]}`
		err = minioClient.SetBucketPolicy(ctx, bucketName, policy)
		if err != nil {
			log.Fatalf("Ошибка установки политики для bucket'а: %v", err)
		}
		log.Printf("Политика доступа для bucket'а '%s' успешно установлена.", bucketName)
	}

	// Проверяем наличие секрета для JWT.
	if os.Getenv("JWT_SECRET_KEY") == "" {
		log.Fatal("Критическая ошибка: переменная окружения JWT_SECRET_KEY не установлена!")
	}

	// Очищаем URL БД от параметров миграций.
	u, err := url.Parse(dbURL)
	if err != nil {
		log.Fatalf("Неверный формат DATABASE_URL: %v", err)
	}
	q := u.Query()
	q.Del("x-migrations-table")
	u.RawQuery = q.Encode()
	mainDbURL := u.String()

	// Инициализируем подключение к БД и зависимости.
	database := db.InitDB(mainDbURL)
	defer database.Close()
	userStore := storage.NewUserStore(database)
	apiServer := &api.APIServer{
		UserStore:   userStore,
		MinioClient: minioClient,
	}

	// Настраиваем и запускаем HTTP-сервер.
	mux := http.NewServeMux()
	apiServer.RegisterProtectedRoutes(mux)
	port := ":8084"
	log.Printf("Сервер запущен на порту %s", port)
	if err := http.ListenAndServe(port, mux); err != nil {
		log.Fatalf("Не удалось запустить сервер: %v", err)
	}
}
