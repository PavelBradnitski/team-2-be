package service

import (
	"context"
	"fmt"
	"log"
	"mime/multipart"
	"path/filepath"
	"time"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/internal/models"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/internal/repository"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
)

const (
	maxFileSize = 20 * 1024 * 1024 // 20 MB
	allowedMIME = "application/pdf"
)

// FileService определяет методы бизнес-логики.
// ИЗМЕНЕНО: Добавляем метод для получения presigned URL
type FileService interface {
	UploadFile(ctx context.Context, fileHeader *multipart.FileHeader) (*models.File, error)
	GetFilePresignedURL(ctx context.Context, id uuid.UUID) (string, error)
	DeleteFile(ctx context.Context, id uuid.UUID) error
}

// ИЗМЕНЕНО: Добавляем клиент MinIO и имя бакета
type fileServiceImpl struct {
	repo        repository.FileRepository
	minioClient *minio.Client
	bucketName  string
}

// ИЗМЕНЕНО: Конструктор теперь принимает клиент MinIO
func NewFileService(repo repository.FileRepository, minioClient *minio.Client, bucketName string) FileService {
	return &fileServiceImpl{
		repo:        repo,
		minioClient: minioClient,
		bucketName:  bucketName,
	}
}

func (s *fileServiceImpl) UploadFile(ctx context.Context, fileHeader *multipart.FileHeader) (*models.File, error) {
	if fileHeader.Size > maxFileSize {
		return nil, fmt.Errorf("файл слишком большой")
	}

	contentType := fileHeader.Header.Get("Content-Type")
	if contentType != allowedMIME {
		return nil, fmt.Errorf("недопустимый тип файла: %s", contentType)
	}

	src, err := fileHeader.Open()
	if err != nil {
		return nil, fmt.Errorf("не удалось открыть файл: %w", err)
	}
	defer src.Close()

	// ИЗМЕНЕНО: Логика сохранения файла
	ext := filepath.Ext(fileHeader.Filename)
	objectName := fmt.Sprintf("%s%s", uuid.New().String(), ext)

	// Загружаем файл в MinIO
	_, err = s.minioClient.PutObject(ctx, s.bucketName, objectName, src, fileHeader.Size, minio.PutObjectOptions{ContentType: contentType})
	if err != nil {
		return nil, fmt.Errorf("не удалось загрузить файл в хранилище: %w", err)
	}

	fileModel := &models.File{
		ID:           uuid.New(),
		OriginalName: fileHeader.Filename,
		StoredName:   objectName, // Имя объекта в MinIO
		FilePath:     objectName, // Используем это поле для хранения имени объекта
		MIMEType:     contentType,
		SizeBytes:    fileHeader.Size,
		CreatedAt:    time.Now(),
	}

	if err := s.repo.Save(ctx, fileModel); err != nil {
		// Откатываем загрузку, если не смогли сохранить метаданные
		s.minioClient.RemoveObject(ctx, s.bucketName, objectName, minio.RemoveObjectOptions{})
		return nil, err
	}

	return fileModel, nil
}

// ДОБАВЛЕНО: Новый метод для генерации временной ссылки на скачивание
func (s *fileServiceImpl) GetFilePresignedURL(ctx context.Context, id uuid.UUID) (string, error) {
	file, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return "", err
	}

	// Генерируем временную ссылку, действительную 1 час
	expiry := time.Hour * 1
	presignedURL, err := s.minioClient.PresignedGetObject(ctx, s.bucketName, file.StoredName, expiry, nil)
	if err != nil {
		return "", fmt.Errorf("не удалось сгенерировать ссылку для скачивания: %w", err)
	}

	return presignedURL.String(), nil
}

func (s *fileServiceImpl) DeleteFile(ctx context.Context, id uuid.UUID) error {
	file, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	// ИЗМЕНЕНО: Удаляем объект из MinIO
	opts := minio.RemoveObjectOptions{}
	err = s.minioClient.RemoveObject(ctx, s.bucketName, file.StoredName, opts)
	if err != nil {
		// Логируем, но не останавливаем процесс, чтобы запись в БД все равно удалилась
		log.Printf("ВНИМАНИЕ: не удалось удалить объект %s из MinIO: %v", file.StoredName, err)
	}

	return s.repo.DeleteByID(ctx, id)
}
