package service

import (
	"context"
	"fmt"
	"log"
	"mime/multipart"
	"path/filepath"
	"time"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/internal/config"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/internal/dto"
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
type FileService interface {
	UploadFile(ctx context.Context, fileHeader *multipart.FileHeader) (*dto.FileUploadResponse, error)
	GetFileData(ctx context.Context, id uuid.UUID) (*dto.FileDisplayInfo, error)
	DeleteFile(ctx context.Context, id uuid.UUID) error
}

type fileServiceImpl struct {
	repo        repository.FileRepository
	minioClient *minio.Client
	minioConfig config.MinioConfig
}

func NewFileService(repo repository.FileRepository, minioClient *minio.Client, cfg config.MinioConfig) FileService {
	return &fileServiceImpl{
		repo:        repo,
		minioClient: minioClient,
		minioConfig: cfg,
	}
}

func (s *fileServiceImpl) UploadFile(ctx context.Context, fileHeader *multipart.FileHeader) (*dto.FileUploadResponse, error) {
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

	ext := filepath.Ext(fileHeader.Filename)
	objectName := fmt.Sprintf("%s%s", uuid.New().String(), ext)

	_, err = s.minioClient.PutObject(ctx, s.minioConfig.BucketName, objectName, src, fileHeader.Size, minio.PutObjectOptions{ContentType: contentType})
	if err != nil {
		return nil, fmt.Errorf("не удалось загрузить файл в хранилище: %w", err)
	}

	fileModel := &models.File{
		ID:           uuid.New(),
		OriginalName: fileHeader.Filename,
		StoredName:   objectName,
		FilePath:     objectName,
		MIMEType:     contentType,
		SizeBytes:    fileHeader.Size,
		CreatedAt:    time.Now(),
	}

	if err := s.repo.Save(ctx, fileModel); err != nil {
		// Откатываем загрузку, если не смогли сохранить метаданные
		s.minioClient.RemoveObject(ctx, s.minioConfig.BucketName, objectName, minio.RemoveObjectOptions{})
		return nil, err
	}

	responseDTO := &dto.FileUploadResponse{
		ID:           fileModel.ID,
		OriginalName: fileModel.OriginalName,
		MIMEType:     fileModel.MIMEType,
		SizeBytes:    fileModel.SizeBytes,
		CreatedAt:    fileModel.CreatedAt,
	}

	return responseDTO, nil
}

func (s *fileServiceImpl) GetFileData(ctx context.Context, id uuid.UUID) (*dto.FileDisplayInfo, error) {
	file, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	expiry := time.Hour * 1
	presignedURL, err := s.minioClient.PresignedGetObject(ctx, s.minioConfig.BucketName, file.StoredName, expiry, nil)
	if err != nil {
		log.Printf("ОШИБКА: не удалось сгенерировать presigned URL: %v", err)
		return nil, fmt.Errorf("не удалось сгенерировать ссылку")
	}

	response := &dto.FileDisplayInfo{
		URL:      presignedURL.String(),
		FileName: file.OriginalName,
		FileSize: file.SizeBytes,
	}

	return response, nil
}

func (s *fileServiceImpl) DeleteFile(ctx context.Context, id uuid.UUID) error {
	file, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	opts := minio.RemoveObjectOptions{}
	err = s.minioClient.RemoveObject(ctx, s.minioConfig.BucketName, file.StoredName, opts)
	if err != nil {
		// Логируем, но не останавливаем процесс, чтобы запись в БД все равно удалилась
		log.Printf("ВНИМАНИЕ: не удалось удалить объект %s из MinIO: %v", file.StoredName, err)
	}

	return s.repo.DeleteByID(ctx, id)
}
