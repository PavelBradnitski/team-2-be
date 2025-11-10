package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"mime"
	"mime/multipart"
	"path/filepath"
	"time"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/internal/dto"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/internal/models"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/internal/repository"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/file-storage-service/internal/storage"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const (
	maxFileSize = 20 * 1024 * 1024 // 20 MB
	allowedMIME = "application/pdf"
	uplaodOp    = "service.UploadFile"
	getFileOp   = "service.GetFileData"
	deleteOp    = "service.DeleteFile"
)

// FileService определяет методы бизнес-логики.
type FileService interface {
	UploadFile(ctx context.Context, fileHeader *multipart.FileHeader) (*dto.FileUploadResponse, error)
	GetFileData(ctx context.Context, id uuid.UUID) (*dto.FileDisplayInfo, error)
	DeleteFile(ctx context.Context, id uuid.UUID) error
}

type fileServiceImpl struct {
	log     *slog.Logger
	repo    repository.FileRepository
	storage storage.FileStorage
}

func NewFileService(
	log *slog.Logger,
	repo repository.FileRepository,
	storage storage.FileStorage,
) FileService {
	return &fileServiceImpl{
		log:     log,
		repo:    repo,
		storage: storage,
	}
}

func (s *fileServiceImpl) UploadFile(ctx context.Context, fileHeader *multipart.FileHeader) (*dto.FileUploadResponse, error) {

	if fileHeader.Size > maxFileSize {
		return nil, fmt.Errorf("файл слишком большой (макс. %d MB)", maxFileSize/1024/1024)
	}

	contentType := mime.TypeByExtension(filepath.Ext(fileHeader.Filename))
	if contentType == "" {
		// Если тип не определен, ставим универсальный двоичный тип
		contentType = "application/octet-stream"
	}

	// 2. Теперь делаем валидацию на основе надежных данных.
	if contentType != allowedMIME {
		return nil, fmt.Errorf("недопустимый тип файла: %s (разрешен только %s)", contentType, allowedMIME)
	}

	src, err := fileHeader.Open()
	if err != nil {
		s.log.Error("не удалось открыть загружаемый файл", slog.String("op", uplaodOp), slog.Any("error", err))
		return nil, fmt.Errorf("%s: %w", uplaodOp, err)
	}
	defer src.Close()

	ext := filepath.Ext(fileHeader.Filename)
	objectName := fmt.Sprintf("%s%s", uuid.New().String(), ext)

	err = s.storage.Upload(ctx, objectName, src, fileHeader.Size, contentType)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", uplaodOp, err)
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
		s.log.Error("не удалось сохранить метаданные файла в БД", slog.String("op", uplaodOp), slog.Any("error", err))
		// Откатываем загрузку, если не смогли сохранить метаданные
		errRollback := s.storage.Delete(ctx, objectName)
		if errRollback != nil {
			s.log.Warn(
				"не удалось откатить загрузку объекта из MinIO после ошибки сохранения в БД",
				slog.String("op", uplaodOp),
				slog.String("objectName", objectName),
				slog.Any("error", errRollback),
			)
		}
		return nil, fmt.Errorf("%s: %w", uplaodOp, err)
	}

	responseDTO := &dto.FileUploadResponse{
		ID:           fileModel.ID,
		OriginalName: fileModel.OriginalName,
		MIMEType:     fileModel.MIMEType,
		SizeBytes:    fileModel.SizeBytes,
		CreatedAt:    fileModel.CreatedAt,
	}

	s.log.Info("файл успешно сохранен", slog.String("id", fileModel.ID.String()), slog.String("originalName", fileModel.OriginalName))

	return responseDTO, nil
}

func (s *fileServiceImpl) GetFileData(ctx context.Context, id uuid.UUID) (*dto.FileDisplayInfo, error) {
	file, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			s.log.Info("файл не найден в БД", slog.String("op", getFileOp), slog.String("id", id.String()))
			return nil, err
		}
		s.log.Error("ошибка получения файла из БД", slog.String("op", getFileOp), slog.String("id", id.String()), slog.Any("error", err))
		return nil, err
	}

	expiry := time.Hour * 1
	presignedURL, err := s.storage.GetPresignedURL(ctx, file.StoredName, expiry)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", getFileOp, err)
	}

	response := &dto.FileDisplayInfo{
		URL:      presignedURL,
		FileName: file.OriginalName,
		FileSize: file.SizeBytes,
	}

	return response, nil
}

func (s *fileServiceImpl) DeleteFile(ctx context.Context, id uuid.UUID) error {
	file, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			s.log.Info("файл для удаления не найден в БД", slog.String("op", deleteOp), slog.String("id", id.String()))
			return err
		}
		s.log.Error("ошибка получения файла из БД перед удалением", slog.String("op", deleteOp), slog.String("id", id.String()), slog.Any("error", err))
		return fmt.Errorf("%s: %w", deleteOp, err)
	}

	err = s.storage.Delete(ctx, file.StoredName)
	if err != nil {
		// Логируем, но не останавливаем процесс, чтобы запись в БД все равно удалилась
		s.log.Warn(
			"не удалось удалить объект из хранилища, но удаление из БД будет продолжено",
			slog.String("op", deleteOp),
			slog.String("objectName", file.StoredName),
			slog.Any("error", err),
		)
	}

	if err := s.repo.DeleteByID(ctx, id); err != nil {
		s.log.Error("не удалось удалить метаданные файла из БД", slog.String("op", deleteOp), slog.String("id", id.String()), slog.Any("error", err))
		return fmt.Errorf("%s: %w", deleteOp, err)
	}

	s.log.Info("файл успешно удален", slog.String("id", id.String()))

	return nil
}
