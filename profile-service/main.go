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
	// Подключаем .env
	err := godotenv.Load()
	if err != nil {
		log.Println("Внимание! Не удалось загрузить env-файл.")
	}

	// Строка подключения к БД
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://user:password@localhost:5432/it_camp_2025_team_2_db?sslmode=disable"
		log.Println("Переменная окружения DATABASE_URL не установлена. Используется значение по умолчанию.")
	}

	log.Println("Запуск миграций базы данных...")
	migrationURL := strings.Replace(dbURL, "postgres://", "pgx5://", 1)
	m, err := migrate.New(
		"file://migrations", // Указываем, где лежат файлы миграций
		migrationURL,        // Строка подключения к БД
	)
	if err != nil {
		log.Fatalf("Ошибка подготовки миграций: %v", err)
	}

	// "Накатываем" миграции
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		// Ошибка migrate.ErrNoChange - это не ошибка, она означает, что БД уже в актуальном состоянии.
		log.Fatalf("Ошибка применения миграций: %v", err)
	}
	log.Println("Миграции успешно применены.")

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

	bucketName := os.Getenv("MINIO_BUCKET_NAME")
	ctx := context.Background()

	// Проверяем, существует ли bucket
	exists, err := minioClient.BucketExists(ctx, bucketName)
	if err != nil {
		log.Fatalf("Ошибка проверки bucket'а в MinIO: %v", err)
	}
	if !exists {
		// Если bucket не существует, создаем его
		err = minioClient.MakeBucket(ctx, bucketName, minio.MakeBucketOptions{})
		if err != nil {
			log.Fatalf("Ошибка создания bucket'а в MinIO: %v", err)
		}
		log.Printf("Bucket '%s' успешно создан в MinIO.", bucketName)

		// Устанавливаем политику доступа "только для чтения" для анонимных пользователей
		policy := `{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Principal":{"AWS":["*"]},"Action":["s3:GetObject"],"Resource":["arn:aws:s3:::` + bucketName + `/*"]}]}`
		err = minioClient.SetBucketPolicy(ctx, bucketName, policy)
		if err != nil {
			log.Fatalf("Ошибка установки политики для bucket'а: %v", err)
		}
		log.Printf("Политика доступа для bucket'а '%s' успешно установлена.", bucketName)
	}

	// Проверяем наличие JWT секрета
	if os.Getenv("JWT_SECRET_KEY") == "" {
		log.Fatal("Критическая ошибка: переменная окружения JWT_SECRET_KEY не установлена!")
	}

	u, err := url.Parse(dbURL)
	if err != nil {
		log.Fatalf("Неверный формат DATABASE_URL: %v", err)
	}

	// Удаляем параметр, специфичный для миграций
	q := u.Query()
	q.Del("x-migrations-table")
	u.RawQuery = q.Encode()

	mainDbURL := u.String()

	// Инициализация БД
	database := db.InitDB(mainDbURL)
	defer database.Close()

	// Создание экземпляра хранилища
	userStore := storage.NewUserStore(database)

	// Создание сервера API с зависимостями
	apiServer := &api.APIServer{
		UserStore:   userStore,
		MinioClient: minioClient,
	}

	// Настройка роутера
	mux := http.NewServeMux()

	// Регистрация публичных и защищенных маршрутов
	apiServer.RegisterProtectedRoutes(mux)

	// Запуск HTTP-сервера
	port := ":8084"
	log.Printf("Сервер запущен на порту %s", port)
	if err := http.ListenAndServe(port, mux); err != nil {
		log.Fatalf("Не удалось запустить сервер: %v", err)
	}
}
