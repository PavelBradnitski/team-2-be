package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/textproto"
	"strings"
	"testing"
	"time"

	minio "github.com/minio/minio-go/v7"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/internal/dto"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/internal/models"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/internal/repository"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/pkg/config"
)

type fakeRepo struct {
	profile         *models.Profile
	profiles        []*models.Profile
	searchIDs       []int64
	getErr          error
	updateErr       error
	createID        int64
	createErr       error
	updateAvatarErr error
	deleteErr       error
	searchErr       error
}

type fakeFile struct {
	*bytes.Reader
}

func (f *fakeFile) Close() error {
	return nil
}

func (f *fakeRepo) Create(ctx context.Context, profile *models.Profile) (int64, error) {
	return f.createID, f.createErr
}

func (f *fakeRepo) GetByID(ctx context.Context, id int64) (*models.Profile, error) {
	if f.profile != nil && f.profile.ID == id {
		return f.profile, f.getErr
	}
	if f.getErr != nil {
		return nil, f.getErr
	}
	// Имитируем "не найдено", если ID не совпадает
	return nil, repository.ErrProfileNotFound
}

func (f *fakeRepo) GetByUserID(ctx context.Context, id int64) (*models.Profile, error) {
	if f.profile != nil && f.profile.ID == id {
		return f.profile, f.getErr
	}
	if f.getErr != nil {
		return nil, f.getErr
	}
	return nil, repository.ErrProfileNotFound
}

func (f *fakeRepo) GetByIDs(ctx context.Context, ids []int64) ([]*models.Profile, error) {
	if f.profiles == nil {
		return []*models.Profile{}, nil
	}
	return f.profiles, nil
}

func (f *fakeRepo) SearchByNames(ctx context.Context, query string) ([]int64, error) {
	if f.searchErr != nil {
		return nil, f.searchErr
	}
	return f.searchIDs, nil
}

func (f *fakeRepo) DeleteByID(ctx context.Context, profileID int64) error {
	if f.profile != nil && f.profile.ID == profileID {
		f.profile = nil
	}
	return f.deleteErr
}

func (f *fakeRepo) UpdateNames(ctx context.Context, id int64, firstName, lastName string) error {
	if f.updateErr != nil {
		return f.updateErr
	}
	f.profile.FirstName = firstName
	f.profile.LastName = lastName
	return nil
}

func (f *fakeRepo) UpdateAvatar(ctx context.Context, id int64, avatarURL *string) error {
	if f.updateAvatarErr != nil {
		return f.updateAvatarErr
	}
	f.profile.AvatarURL = avatarURL
	return nil
}

type fakeStorage struct {
	bucketExists    bool
	putObjectErr    error
	presignedURLErr error
	lastObject      string
	removed         string
	presignedURLFor string
}

func (s *fakeStorage) BucketExists(ctx context.Context, bucketName string) (bool, error) {
	return s.bucketExists, nil
}

func (s *fakeStorage) MakeBucket(ctx context.Context, bucketName string, opts minio.MakeBucketOptions) error {
	s.bucketExists = true
	return nil
}

func (s *fakeStorage) SetBucketPolicy(ctx context.Context, bucketName, policy string) error {
	return nil
}

func (s *fakeStorage) PutObject(ctx context.Context, bucketName, objectName string, reader io.Reader, objectSize int64, opts minio.PutObjectOptions) (minio.UploadInfo, error) {
	if s.putObjectErr != nil {
		return minio.UploadInfo{}, s.putObjectErr
	}
	buf, _ := io.ReadAll(reader)
	if int64(len(buf)) != objectSize {
		return minio.UploadInfo{}, errors.New("size mismatch")
	}
	s.lastObject = objectName
	return minio.UploadInfo{}, nil
}

func (s *fakeStorage) RemoveObject(ctx context.Context, bucketName, objectName string, opts minio.RemoveObjectOptions) error {
	s.removed = objectName
	return nil
}

func (s *fakeStorage) GetPresignedURL(ctx context.Context, objectName string, expires time.Duration) (string, error) {
	if s.presignedURLErr != nil {
		return "", s.presignedURLErr
	}
	s.presignedURLFor = objectName
	return fmt.Sprintf("https://fake-storage.com/presigned/%s?expires=%s", objectName, expires), nil
}

type fakeUserServiceClient struct {
	GetProfileIDsForUserIDsFunc func(ctx context.Context, userIDs []int64) (map[int64]int64, error)
}

func (m *fakeUserServiceClient) GetProfileIDsForUserIDs(ctx context.Context, userIDs []int64) (map[int64]int64, error) {
	if m.GetProfileIDsForUserIDsFunc != nil {
		return m.GetProfileIDsForUserIDsFunc(ctx, userIDs)
	}
	return make(map[int64]int64), nil
}

func TestProfileService_UpdateProfile(t *testing.T) {
	repo := &fakeRepo{
		profile: &models.Profile{ID: 1, FirstName: "Иван", LastName: "Иванов"},
	}
	storage := &fakeStorage{bucketExists: true}
	userServiceClient := &fakeUserServiceClient{}
	cfg := &config.Config{
		Minio: config.MinioConfig{
			Bucket:         "avatars",
			Endpoint:       "localhost:9000",
			PublicEndpoint: "cdn.example.com",
		},
	}
	svc := NewProfileService(repo, storage, cfg, userServiceClient, slogDiscard())

	resp, err := svc.UpdateProfile(context.Background(), 1, dto.UpdateProfileRequest{
		FirstName: "Петр",
		LastName:  "Петров",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if resp.FirstName != "Петр" || resp.LastName != "Петров" {
		t.Fatalf("unexpected response %+v", resp)
	}
}

func TestProfileService_UploadPhoto(t *testing.T) {
	repo := &fakeRepo{
		profile: &models.Profile{ID: 42, FirstName: "Иван", LastName: "Иванов"},
	}
	storage := &fakeStorage{bucketExists: true}
	userServiceClient := &fakeUserServiceClient{}
	cfg := &config.Config{
		Minio: config.MinioConfig{
			Bucket:         "avatars",
			Endpoint:       "storage.local",
			PublicEndpoint: "cdn.example.com",
		},
	}
	svc := NewProfileService(repo, storage, cfg, userServiceClient, slogDiscard())

	body := []byte("fake-image")
	file := &fakeFile{bytes.NewReader(body)}
	header := &multipart.FileHeader{
		Filename: "avatar.png",
		Size:     int64(len(body)),
		Header:   textproto.MIMEHeader{"Content-Type": []string{"image/png"}},
	}

	returnedURL, err := svc.UploadPhoto(context.Background(), 42, file, header)
	// Assert
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !strings.Contains(returnedURL, "presigned") {
		t.Errorf("expected a presigned URL to be returned, but got %s", returnedURL)
	}

	if repo.profile.AvatarURL == nil {
		t.Fatal("avatar object name was not stored in repository (is nil)")
	}

	if strings.HasPrefix(*repo.profile.AvatarURL, "http") {
		t.Errorf("expected object name to be stored in repo, but got a full URL: %s", *repo.profile.AvatarURL)
	}

	if storage.lastObject == "" {
		t.Fatal("expected storage.PutObject to be called")
	}

	if *repo.profile.AvatarURL != storage.lastObject {
		t.Errorf("object name in repo (%s) does not match object name in storage (%s)", *repo.profile.AvatarURL, storage.lastObject)
	}
}

func TestProfileService_DeletePhoto(t *testing.T) {
	existingURL := "https://cdn.example.com/avatars/42-test.png"
	repo := &fakeRepo{
		profile: &models.Profile{ID: 42, FirstName: "Иван", LastName: "Иванов", AvatarURL: &existingURL},
	}
	storage := &fakeStorage{bucketExists: true}
	userServiceClient := &fakeUserServiceClient{}
	cfg := &config.Config{
		Minio: config.MinioConfig{
			Bucket:         "avatars",
			Endpoint:       "storage.local",
			PublicEndpoint: "cdn.example.com",
		},
	}
	svc := NewProfileService(repo, storage, cfg, userServiceClient, slogDiscard())

	if err := svc.DeletePhoto(context.Background(), 42); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if repo.profile.AvatarURL != nil {
		t.Fatalf("expected avatar to be cleared")
	}
	if storage.removed == "" {
		t.Fatalf("expected RemoveObject to be called")
	}
}

func slogDiscard() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}
