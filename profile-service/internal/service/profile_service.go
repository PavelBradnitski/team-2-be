package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"path"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	minio "github.com/minio/minio-go/v7"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/internal/dto"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/internal/models"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/internal/repository"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/pkg/config"
)

type ProfileService struct {
	repo              repository.ProfileRepository
	minio             ObjectStorage
	userServiceClient UserServiceClient
	minioCfg          config.MinioConfig
	logger            *slog.Logger
}

type UserServiceClient interface {
	GetProfileIDsForUserIDs(ctx context.Context, userIDs []int64) (map[int64]int64, error)
}

// Service - это интерфейс, определяющий контракт для ProfileService.
// Handler будет зависеть от этого интерфейса, а не от конкретной структуры.
type Service interface {
	CreateProfile(ctx context.Context, req dto.CreateProfileRequest) (int64, error)
	GetProfile(ctx context.Context, userID int64) (*dto.ProfileResponse, error)
	UpdateProfile(ctx context.Context, userID int64, req dto.UpdateProfileRequest) (*dto.ProfileResponse, error)
	UploadPhoto(ctx context.Context, userID int64, file multipart.File, header *multipart.FileHeader) (string, error)
	DeletePhoto(ctx context.Context, userID int64) error
	GetProfiles(ctx context.Context, ids []int64) (map[string]dto.ProfileResponse, error)
	SearchProfiles(ctx context.Context, query string) ([]int64, error)
	DeleteProfileByID(ctx context.Context, profileID int64) error
}

type ObjectStorage interface {
	BucketExists(ctx context.Context, bucketName string) (bool, error)
	MakeBucket(ctx context.Context, bucketName string, opts minio.MakeBucketOptions) error
	SetBucketPolicy(ctx context.Context, bucketName, policy string) error
	PutObject(ctx context.Context, bucketName, objectName string, reader io.Reader, objectSize int64, opts minio.PutObjectOptions) (minio.UploadInfo, error)
	RemoveObject(ctx context.Context, bucketName, objectName string, opts minio.RemoveObjectOptions) error
	GetPresignedURL(ctx context.Context, objectName string, expires time.Duration) (string, error)
}

func NewProfileService(
	repo repository.ProfileRepository,
	minioClient ObjectStorage,
	cfg *config.Config,
	userServiceClient UserServiceClient,
	logger *slog.Logger,
) *ProfileService {
	return &ProfileService{
		repo:              repo,
		minio:             minioClient,
		userServiceClient: userServiceClient,
		minioCfg:          cfg.Minio,
		logger:            logger,
	}
}

func (s *ProfileService) EnsureMinioSetup(ctx context.Context) error {
	exists, err := s.minio.BucketExists(ctx, s.minioCfg.Bucket)
	if err != nil {
		return fmt.Errorf("check minio bucket: %w", err)
	}
	if exists {
		return nil
	}
	if err := s.minio.MakeBucket(ctx, s.minioCfg.Bucket, minio.MakeBucketOptions{}); err != nil {
		return fmt.Errorf("create minio bucket: %w", err)
	}
	policy := fmt.Sprintf(
		`{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Principal":{"AWS":["*"]},"Action":["s3:GetObject"],"Resource":["arn:aws:s3:::%s/*"]}]}`,
		s.minioCfg.Bucket,
	)
	if err := s.minio.SetBucketPolicy(ctx, s.minioCfg.Bucket, policy); err != nil {
		return fmt.Errorf("set minio bucket policy: %w", err)
	}
	return nil
}

func (s *ProfileService) CreateProfile(ctx context.Context, req dto.CreateProfileRequest) (int64, error) {
	if err := validateName(req.FirstName); err != nil {
		return 0, err
	}
	if err := validateName(req.LastName); err != nil {
		return 0, err
	}

	id, err := s.repo.Create(ctx, &models.Profile{
		FirstName: req.FirstName,
		LastName:  req.LastName,
	})
	if err != nil {
		return 0, fmt.Errorf("create profile: %w", err)
	}
	return id, nil
}

func (s *ProfileService) GetProfile(ctx context.Context, userID int64) (*dto.ProfileResponse, error) {
	const op = "service.GetProfile"
	profile, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		if err == repository.ErrProfileNotFound {
			return nil, err
		}
		return nil, fmt.Errorf("get profile by user id: %w", err)
	}

	response := toProfileResponse(profile)
	if profile.AvatarURL != nil && *profile.AvatarURL != "" {
		objectName := *profile.AvatarURL

		expires := time.Hour * 24

		presignedURL, err := s.minio.GetPresignedURL(ctx, objectName, expires)
		if err != nil {
			s.logger.Error("failed to generate presigned url for profile", "op", op, "objectName", objectName, "error", err)
			response.AvatarURL = nil
		} else {
			response.AvatarURL = &presignedURL
		}
	}
	return response, nil
}

func (s *ProfileService) GetProfiles(ctx context.Context, userIDs []int64) (map[string]dto.ProfileResponse, error) {
	const op = "service.GetProfiles"
	userToProfileMap, err := s.userServiceClient.GetProfileIDsForUserIDs(ctx, userIDs)
	if err != nil {
		return nil, fmt.Errorf("%s: failed to get profile ids from user-service: %w", op, err)
	}

	profileIDs := make([]int64, 0, len(userToProfileMap))
	for _, profileID := range userToProfileMap {
		profileIDs = append(profileIDs, profileID)
	}

	if len(profileIDs) == 0 {
		return make(map[string]dto.ProfileResponse), nil
	}
	profiles, err := s.repo.GetByIDs(ctx, userIDs)
	if err != nil {
		return nil, fmt.Errorf("get profiles by ids: %w", err)
	}

	result := make(map[string]dto.ProfileResponse, len(profiles))
	expires := time.Hour * 24
	for _, profile := range profiles {
		response := toProfileResponse(profile)

		if profile.AvatarURL != nil && *profile.AvatarURL != "" {
			objectName := *profile.AvatarURL
			presignedURL, err := s.minio.GetPresignedURL(ctx, objectName, expires)
			if err != nil {
				s.logger.Error("failed to generate presigned url for batch get", "op", op, "objectName", objectName, "error", err)
				response.AvatarURL = nil
			} else {
				response.AvatarURL = &presignedURL
			}
		}
		result[strconv.FormatInt(profile.ID, 10)] = *response
	}
	return result, nil
}

func (s *ProfileService) SearchProfiles(ctx context.Context, query string) ([]int64, error) {
	const op = "service.SearchProfiles"

	trimmedQuery := strings.TrimSpace(query)
	if len(trimmedQuery) < 2 {
		return []int64{}, nil
	}

	profileIDs, err := s.repo.SearchByNames(ctx, trimmedQuery)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return profileIDs, nil
}

func (s *ProfileService) UpdateProfile(ctx context.Context, userID int64, req dto.UpdateProfileRequest) (*dto.ProfileResponse, error) {
	if err := validateName(req.FirstName); err != nil {
		return nil, err
	}
	if err := validateName(req.LastName); err != nil {
		return nil, err
	}
	profile, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		if err == repository.ErrProfileNotFound {
			return nil, err
		}
		return nil, fmt.Errorf("get profile by user id: %w", err)
	}
	if err := s.repo.UpdateNames(ctx, profile.ID, req.FirstName, req.LastName); err != nil {
		if err == repository.ErrProfileNotFound {
			return nil, err
		}
		return nil, fmt.Errorf("update profile: %w", err)
	}

	return s.GetProfile(ctx, profile.ID)
}

func (s *ProfileService) UploadPhoto(ctx context.Context, userID int64, file multipart.File, header *multipart.FileHeader) (string, error) {
	objectName := buildObjectName(userID, header.Filename)
	if _, err := s.minio.PutObject(ctx, s.minioCfg.Bucket, objectName, file, header.Size, minio.PutObjectOptions{
		ContentType: header.Header.Get("Content-Type"),
	}); err != nil {
		return "", fmt.Errorf("upload photo to minio: %w", err)
	}

	profile, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		if err == repository.ErrProfileNotFound {
			return "", err
		}
		return "", fmt.Errorf("get profile by user id: %w", err)
	}

	if err := s.repo.UpdateAvatar(ctx, profile.ID, &objectName); err != nil {
		return "", fmt.Errorf("save avatar url: %w", err)
	}

	expires := time.Hour * 1
	presignedURL, err := s.minio.GetPresignedURL(ctx, objectName, expires)
	if err != nil {
		s.logger.Error("failed to generate presigned url after upload", "op", "UploadPhoto", "error", err)
		return "", nil
	}

	return presignedURL, nil
}

func (s *ProfileService) DeletePhoto(ctx context.Context, userID int64) error {
	profile, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		return err
	}
	if profile.AvatarURL != nil && *profile.AvatarURL != "" {
		objectName := path.Base(*profile.AvatarURL)
		if err := s.minio.RemoveObject(ctx, s.minioCfg.Bucket, objectName, minio.RemoveObjectOptions{}); err != nil {
			s.logger.Warn("failed to remove avatar from minio", slog.Any("error", err))
		}
	}
	return s.repo.UpdateAvatar(ctx, profile.ID, nil)
}

func toProfileResponse(profile *models.Profile) *dto.ProfileResponse {
	return &dto.ProfileResponse{
		FirstName: profile.FirstName,
		LastName:  profile.LastName,
		AvatarURL: profile.AvatarURL,
	}
}

func validateName(name string) error {
	length := utf8.RuneCountInString(name)
	if length == 0 || length > 255 {
		return fmt.Errorf("name must be between 1 and 255 characters")
	}
	return nil
}

func buildObjectName(userID int64, filename string) string {
	extension := path.Ext(filename)
	base := strings.TrimSuffix(filename, extension)
	if base == "" {
		base = "avatar"
	}
	return fmt.Sprintf("%d-%s-%s%s", userID, uuid.NewString(), slugify(base), extension)
}

func slugify(value string) string {
	value = strings.ToLower(value)
	value = strings.ReplaceAll(value, " ", "-")
	value = strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			return r
		}
		return '-'
	}, value)
	value = strings.Trim(value, "-")
	if value == "" {
		return "file"
	}
	return value
}

// DeleteProfileByID удаляет профиль и связанный с ним аватар.
func (s *ProfileService) DeleteProfileByID(ctx context.Context, profileID int64) error {
	const op = "service.DeleteProfileByID"

	profile, err := s.repo.GetByID(ctx, profileID)
	if err != nil {
		if errors.Is(err, repository.ErrProfileNotFound) {
			return err
		}
		return fmt.Errorf("%s: get profile: %w", op, err)
	}

	if profile.AvatarURL != nil && *profile.AvatarURL != "" {
		objectName := *profile.AvatarURL
		err := s.minio.RemoveObject(ctx, s.minioCfg.Bucket, objectName, minio.RemoveObjectOptions{})
		if err != nil {
			s.logger.Warn("failed to remove avatar from minio during profile deletion", "op", op, "objectName", objectName, "error", err)
		}
	}

	return s.repo.DeleteByID(ctx, profileID)
}
