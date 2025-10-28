package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strconv"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/api"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/db"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/storage"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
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
	m, err := migrate.New(
		"file://db/migrations", // Указываем, где лежат файлы миграций
		dbURL,                  // Строка подключения к БД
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
	accessKeyID := os.Getenv("MINIO_ACCESS_KEY")
	secretAccessKey := os.Getenv("MINIO_SECRET_KEY")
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

	// Инициализация БД
	database := db.InitDB(dbURL)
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
	port := ":8080"
	log.Printf("Сервер запущен на порту %s", port)
	if err := http.ListenAndServe(port, mux); err != nil {
		log.Fatalf("Не удалось запустить сервер: %v", err)
	}
}
