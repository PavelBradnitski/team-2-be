package service

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/clients"
	clientMocks "gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/clients/mocks"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/dto"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/models"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/repository"
	repoMocks "gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/document-service/internal/repository/mocks"
	gomock "go.uber.org/mock/gomock"
)

// setupMocks - хелпер для создания всех моков и сервиса
func setupMocks(t *testing.T) (*DocumentService, *repoMocks.MockDocumentRepository, *clientMocks.MockFileStorageClient, *clientMocks.MockInteractionClient, *clientMocks.MockProfileClient, *clientMocks.MockCategoryClient) {
	mockCtrl := gomock.NewController(t)

	repo := repoMocks.NewMockDocumentRepository(mockCtrl)
	fileClient := clientMocks.NewMockFileStorageClient(mockCtrl)
	interactionClient := clientMocks.NewMockInteractionClient(mockCtrl)
	profileClient := clientMocks.NewMockProfileClient(mockCtrl)
	categoryClient := clientMocks.NewMockCategoryClient(mockCtrl)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	service := NewDocumentService(repo, fileClient, interactionClient, profileClient, categoryClient, logger)

	return service, repo, fileClient, interactionClient, profileClient, categoryClient
}

func TestDocumentService_ListDocuments(t *testing.T) {
	ctx := context.Background()
	params := dto.ListDocumentsParams{Limit: 10}
	userID := int64(1)
	userRole := "admin"

	t.Run("success happy path", func(t *testing.T) {
		// --- Arrange ---
		service, repo, _, interactionClient, profileClient, categoryClient := setupMocks(t)

		docsFromRepo := []models.Document{
			{ID: 10, Title: "Doc A", AuthorID: 100, CategoryID: 1, CreatedAt: time.Now()},
			{ID: 11, Title: "Doc B", AuthorID: 101, CategoryID: 2, CreatedAt: time.Now()},
		}
		repo.EXPECT().GetWithFilters(ctx, gomock.Any()).Return(docsFromRepo, nil)

		interactionClient.EXPECT().GetInteractionsForDocuments(gomock.Any(), []int64{10, 11}, userID).Return(
			map[int64]clients.InteractionData{
				10: {Likes: 5},
				11: {Likes: 2},
			}, nil,
		)
		profileClient.EXPECT().GetProfilesInfo(gomock.Any(), []int64{100, 101}).Return(
			map[int64]clients.ProfileInfo{
				100: {FirstName: "John", LastName: "Doe"},
				101: {FirstName: "Jane", LastName: "Smith"},
			}, nil,
		)
		categoryClient.EXPECT().GetCategoriesInfo(gomock.Any(), gomock.Any()).Return(
			map[int64]clients.CategoryInfo{
				1: {Name: "Reports"},
				2: {Name: "Manuals"},
			}, nil,
		)

		// --- Act ---
		result, err := service.ListDocuments(ctx, params, userID, userRole)

		// --- Assert ---
		require.NoError(t, err)
		require.NotNil(t, result)
		assert.Len(t, result.Documents, 2)
		assert.Equal(t, "John Doe", result.Documents[0].AuthorName)
		assert.Equal(t, "Reports", result.Documents[0].CategoryName)
		assert.Equal(t, 5, result.Documents[0].Likes)
	})

	t.Run("repository returns error", func(t *testing.T) {
		// --- Arrange ---
		service, repo, _, _, _, _ := setupMocks(t)
		repo.EXPECT().GetWithFilters(ctx, gomock.Any()).Return(nil, errors.New("db error"))

		// --- Act ---
		result, err := service.ListDocuments(ctx, params, userID, userRole)

		// --- Assert ---
		require.Error(t, err)
		assert.Nil(t, result)
		assert.Contains(t, err.Error(), "db error")
	})

	t.Run("one of the clients returns error", func(t *testing.T) {
		// --- Arrange ---
		service, repo, _, interactionClient, profileClient, categoryClient := setupMocks(t)
		repo.EXPECT().GetWithFilters(ctx, gomock.Any()).Return([]models.Document{{ID: 10}}, nil)

		interactionClient.EXPECT().GetInteractionsForDocuments(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, errors.New("interaction service unavailable"))
		profileClient.EXPECT().GetProfilesInfo(gomock.Any(), gomock.Any()).Return(map[int64]clients.ProfileInfo{}, nil)     // Must not error
		categoryClient.EXPECT().GetCategoriesInfo(gomock.Any(), gomock.Any()).Return(map[int64]clients.CategoryInfo{}, nil) // Must not error

		// --- Act ---
		result, err := service.ListDocuments(ctx, params, userID, userRole)

		// --- Assert ---
		require.Error(t, err)
		assert.Nil(t, result)
		assert.Contains(t, err.Error(), "interaction service unavailable")
	})
}

func TestDocumentService_DeleteDocument(t *testing.T) {
	ctx := context.Background()
	docID := int64(10)
	ownerID := int64(1)
	adminID := int64(2)
	otherUserID := int64(3)

	doc := &models.Document{ID: docID, AuthorID: ownerID, FileID: "file-uuid-123"}

	t.Run("success by owner", func(t *testing.T) {
		// --- Arrange ---
		service, repo, fileClient, _, _, _ := setupMocks(t)

		repo.EXPECT().GetByID(ctx, docID).Return(doc, nil)
		repo.EXPECT().Delete(ctx, docID).Return(nil)
		fileClient.EXPECT().DeleteFile(ctx, doc.FileID).Return(nil)

		// --- Act ---
		err := service.DeleteDocument(ctx, docID, ownerID, "user")

		// --- Assert ---
		require.NoError(t, err)
	})

	t.Run("success by admin", func(t *testing.T) {
		// --- Arrange ---
		service, repo, fileClient, _, _, _ := setupMocks(t)

		repo.EXPECT().GetByID(ctx, docID).Return(doc, nil)
		repo.EXPECT().Delete(ctx, docID).Return(nil)
		fileClient.EXPECT().DeleteFile(ctx, doc.FileID).Return(nil)

		// --- Act ---
		err := service.DeleteDocument(ctx, docID, adminID, "admin")

		// --- Assert ---
		require.NoError(t, err)
	})

	t.Run("forbidden for other user", func(t *testing.T) {
		// --- Arrange ---
		service, repo, _, _, _, _ := setupMocks(t)
		repo.EXPECT().GetByID(ctx, docID).Return(doc, nil)

		repo.EXPECT().Delete(gomock.Any(), gomock.Any()).Times(0)

		// --- Act ---
		err := service.DeleteDocument(ctx, docID, otherUserID, "user")

		// --- Assert ---
		require.Error(t, err)
		assert.Equal(t, ErrForbidden, err)
	})

	t.Run("document not found", func(t *testing.T) {
		// --- Arrange ---
		service, repo, _, _, _, _ := setupMocks(t)
		repo.EXPECT().GetByID(ctx, docID).Return(nil, repository.ErrDocumentNotFound)

		// --- Act ---
		err := service.DeleteDocument(ctx, docID, ownerID, "user")

		// --- Assert ---
		require.Error(t, err)
		assert.Equal(t, repository.ErrDocumentNotFound, err)
	})

	t.Run("file deletion fails but operation succeeds", func(t *testing.T) {
		// --- Arrange ---
		service, repo, fileClient, _, _, _ := setupMocks(t)

		repo.EXPECT().GetByID(ctx, docID).Return(doc, nil)
		repo.EXPECT().Delete(ctx, docID).Return(nil)
		fileClient.EXPECT().DeleteFile(ctx, doc.FileID).Return(errors.New("minio is down"))

		// --- Act ---
		err := service.DeleteDocument(ctx, docID, ownerID, "user")

		// --- Assert ---
		require.NoError(t, err)
	})
}
