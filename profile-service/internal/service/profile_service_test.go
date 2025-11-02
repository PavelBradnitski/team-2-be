package service

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"mime/multipart"
	"net/textproto"
	"testing"

	minio "github.com/minio/minio-go/v7"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/internal/dto"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/internal/models"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/pkg/config"
)

type fakeRepo struct {
	profile         *models.Profile
	getErr          error
	updateErr       error
	createID        int64
	createErr       error
	updateAvatarErr error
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
	return f.profile, f.getErr
}

func (f *fakeRepo) GetByUserID(ctx context.Context, id int64) (*models.Profile, error) {
	return f.profile, f.getErr
}

func (f *fakeRepo) GetByIDs(ctx context.Context, ids []int64) ([]*models.Profile, error) {
	return []*models.Profile{f.profile}, nil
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
	bucketExists bool
	putObjectErr error
	lastObject   string
	removed      string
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

func TestProfileService_UpdateProfile(t *testing.T) {
	repo := &fakeRepo{
		profile: &models.Profile{ID: 1, FirstName: "Иван", LastName: "Иванов"},
	}
	storage := &fakeStorage{bucketExists: true}
	cfg := &config.Config{
		Minio: config.MinioConfig{
			Bucket:         "avatars",
			Endpoint:       "localhost:9000",
			PublicEndpoint: "cdn.example.com",
		},
	}
	svc := NewProfileService(repo, storage, cfg, slogDiscard())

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
	cfg := &config.Config{
		Minio: config.MinioConfig{
			Bucket:         "avatars",
			Endpoint:       "storage.local",
			PublicEndpoint: "cdn.example.com",
		},
	}
	svc := NewProfileService(repo, storage, cfg, slogDiscard())

	body := []byte("fake-image")
	file := &fakeFile{bytes.NewReader(body)}
	header := &multipart.FileHeader{
		Filename: "avatar.png",
		Size:     int64(len(body)),
		Header:   textproto.MIMEHeader{"Content-Type": []string{"image/png"}},
	}

	url, err := svc.UploadPhoto(context.Background(), 42, file, header)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if repo.profile.AvatarURL == nil || *repo.profile.AvatarURL != url {
		t.Fatalf("avatar URL was not stored in repository")
	}
	if storage.lastObject == "" {
		t.Fatalf("expected minio PutObject to be called")
	}
}

func TestProfileService_DeletePhoto(t *testing.T) {
	existingURL := "https://cdn.example.com/avatars/42-test.png"
	repo := &fakeRepo{
		profile: &models.Profile{ID: 42, FirstName: "Иван", LastName: "Иванов", AvatarURL: &existingURL},
	}
	storage := &fakeStorage{bucketExists: true}
	cfg := &config.Config{
		Minio: config.MinioConfig{
			Bucket:         "avatars",
			Endpoint:       "storage.local",
			PublicEndpoint: "cdn.example.com",
		},
	}
	svc := NewProfileService(repo, storage, cfg, slogDiscard())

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
