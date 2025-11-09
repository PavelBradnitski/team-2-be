package service

import (
	"io"
	"log/slog"
	"testing"

	mock_clients "gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/interaction-service/internal/clients/mocks"
	mock_repo "gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/interaction-service/internal/repository/mocks"
	"go.uber.org/mock/gomock"
)

// setupServiceTest настраивает окружение для одного теста сервиса.
func setupServiceTest(t *testing.T) (*interactionService, *mock_repo.MockInteractionRepository, *mock_clients.MockProfileClient) {
	ctrl := gomock.NewController(t)
	mockRepo := mock_repo.NewMockInteractionRepository(ctrl)
	mockProfileClient := mock_clients.NewMockProfileClient(ctrl)
	testLogger := slog.New(slog.NewTextHandler(io.Discard, nil))

	service := &interactionService{
		repo:          mockRepo,
		profileClient: mockProfileClient,
		log:           testLogger,
	}

	return service, mockRepo, mockProfileClient
}

// func TestInteractionService_ListComments(t *testing.T) {
// 	const testToken = "Bearer valid-token"
// 	ctx := context.WithValue(context.Background(), contextkeys.AuthTokenKey, testToken)

// 	t.Run("Success - with profile enrichment", func(t *testing.T) {
// 		// --- Arrange ---
// 		service, mockRepo, mockProfileClient := setupServiceTest(t)

// 		repoComments := []models.Comment{
// 			{ID: 1, UserID: 101, Text: "Comment 1"},
// 			{ID: 2, UserID: 102, Text: "Comment 2"},
// 		}
// 		mockRepo.EXPECT().GetCommentsByDocumentID(ctx, int64(1), 10, 0).Return(repoComments, nil)

// 		profileData := map[int64]clients.ProfileInfo{
// 			101: {ID: 101, FirstName: "John", LastName: "Doe"},
// 			102: {ID: 102, FirstName: "Jane", LastName: "Smith"},
// 		}
// 		mockProfileClient.EXPECT().GetProfilesInfo(ctx, []int64{101, 102}, testToken).Return(profileData, nil)

// 		// --- Act ---
// 		result, err := service.ListComments(ctx, 1, 10, 0)

// 		// --- Assert ---
// 		require.NoError(t, err)
// 		require.Len(t, result, 2)
// 		assert.Equal(t, "John", result[0].Author.FirstName)
// 		assert.Equal(t, "Doe", result[0].Author.LastName)
// 		assert.Equal(t, "Jane", result[1].Author.FirstName)
// 	})

// 	t.Run("Success - repository returns empty", func(t *testing.T) {
// 		service, mockRepo, _ := setupServiceTest(t)
// 		mockRepo.EXPECT().GetCommentsByDocumentID(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return([]models.Comment{}, nil)

// 		result, err := service.ListComments(ctx, 1, 10, 0)

// 		require.NoError(t, err)
// 		assert.Empty(t, result)
// 	})

// 	t.Run("Graceful Degradation - profile service fails", func(t *testing.T) {
// 		service, mockRepo, mockProfileClient := setupServiceTest(t)

// 		repoComments := []models.Comment{
// 			{ID: 1, UserID: 101, Text: "Comment 1"},
// 		}
// 		mockRepo.EXPECT().GetCommentsByDocumentID(ctx, int64(1), 10, 0).Return(repoComments, nil)

// 		mockProfileClient.EXPECT().GetProfilesByIDs(ctx, []int64{101}, testToken).Return(nil, errors.New("network error"))

// 		result, err := service.ListComments(ctx, 1, 10, 0)

// 		require.NoError(t, err)
// 		require.Len(t, result, 1)

// 		assert.Equal(t, int64(101), result[0].Author.ID)
// 		assert.Empty(t, result[0].Author.FirstName)
// 		assert.Empty(t, result[0].Author.LastName)
// 	})

// 	t.Run("Failure - repository fails", func(t *testing.T) {
// 		service, mockRepo, _ := setupServiceTest(t)
// 		expectedErr := errors.New("database is down")
// 		mockRepo.EXPECT().GetCommentsByDocumentID(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, expectedErr)

// 		_, err := service.ListComments(ctx, 1, 10, 0)

// 		require.Error(t, err)
// 		assert.Equal(t, expectedErr, err)
// 	})
// }

// func TestInteractionService_GetInteractionData(t *testing.T) {
// 	const testToken = "Bearer valid-token"
// 	ctx := context.WithValue(context.Background(), contextkeys.AuthTokenKey, testToken)

// 	t.Run("Success - correctly gathers unique IDs for enrichment", func(t *testing.T) {
// 		service, mockRepo, mockProfileClient := setupServiceTest(t)

// 		repoData := map[int64]models.InteractionData{
// 			1: {
// 				DocumentID: 1, Likes: 5, Comments: []models.CommentResponse{
// 					{ID: 10, Author: models.AuthorInfo{ID: 201}},
// 					{ID: 11, Author: models.AuthorInfo{ID: 202}},
// 				},
// 			},
// 			2: {
// 				DocumentID: 2, Likes: 1, Comments: []models.CommentResponse{
// 					{ID: 12, Author: models.AuthorInfo{ID: 201}},
// 				},
// 			},
// 		}
// 		mockRepo.EXPECT().GetInteractionData(ctx, []int64{1, 2}, int64(123)).Return(repoData, nil)

// 		profileData := map[int64]clients.ProfileInfo{
// 			201: {ID: 201, FirstName: "UserA"},
// 			202: {ID: 202, FirstName: "UserB"},
// 		}
// 		// Используем gomock.InAnyOrder, т.к. порядок ID из map не гарантирован
// 		mockProfileClient.EXPECT().GetProfilesByIDs(ctx, gomock.InAnyOrder([]int64{201, 202}), testToken).Return(profileData, nil)

// 		result, err := service.GetInteractionData(ctx, []int64{1, 2}, 123)

// 		require.NoError(t, err)
// 		assert.Equal(t, "UserA", result[1].Comments[0].Author.FirstName)
// 		assert.Equal(t, "UserB", result[1].Comments[1].Author.FirstName)
// 		assert.Equal(t, "UserA", result[2].Comments[0].Author.FirstName)
// 	})
// }

// func TestInteractionService_ListReadByUsers(t *testing.T) {
// 	const testToken = "Bearer valid-token"
// 	ctx := context.WithValue(context.Background(), contextkeys.AuthTokenKey, testToken)
// 	t.Run("Success - with profile enrichment", func(t *testing.T) {
// 		service, mockRepo, mockProfileClient := setupServiceTest(t)

// 		repoStatuses := []models.ReadStatus{
// 			{UserID: 101},
// 			{UserID: 102},
// 		}
// 		mockRepo.EXPECT().GetReadByUsers(ctx, int64(1), 10, 0).Return(repoStatuses, nil)

// 		profileData := map[int64]clients.ProfileInfo{
// 			101: {ID: 101, FirstName: "John"},
// 			102: {ID: 102, FirstName: "Jane"},
// 		}
// 		mockProfileClient.EXPECT().GetProfilesByIDs(ctx, []int64{101, 102}, testToken).Return(profileData, nil)

// 		result, err := service.ListReadByUsers(ctx, 1, 10, 0)

// 		require.NoError(t, err)
// 		require.Len(t, result, 2)
// 		assert.Equal(t, "John", result[0].FirstName)
// 		assert.Equal(t, "Jane", result[1].FirstName)
// 	})

// 	t.Run("Graceful Degradation - profile service fails", func(t *testing.T) {
// 		service, mockRepo, mockProfileClient := setupServiceTest(t)

// 		repoStatuses := []models.ReadStatus{{UserID: 101}}
// 		mockRepo.EXPECT().GetReadByUsers(ctx, int64(1), 10, 0).Return(repoStatuses, nil)
// 		mockProfileClient.EXPECT().GetProfilesByIDs(ctx, []int64{101}, testToken).Return(nil, errors.New("network error"))

// 		result, err := service.ListReadByUsers(ctx, 1, 10, 0)

// 		require.NoError(t, err)
// 		require.Len(t, result, 1)
// 		assert.Equal(t, int64(101), result[0].ID)
// 		assert.Empty(t, result[0].FirstName)
// 	})
// }

// // --- Тесты на "простые" методы (проброс вызова в репозиторий) ---

// func TestInteractionService_SimplePassThrough(t *testing.T) {
// 	ctxWithNoToken := context.Background() // Для этих методов токен не важен

// 	t.Run("LikeDocument", func(t *testing.T) {
// 		service, mockRepo, _ := setupServiceTest(t)
// 		mockRepo.EXPECT().AddLike(ctxWithNoToken, int64(1), int64(123)).Return(true, nil)
// 		created, err := service.LikeDocument(ctxWithNoToken, 1, 123)
// 		assert.NoError(t, err)
// 		assert.True(t, created)
// 	})

// 	t.Run("UnlikeDocument", func(t *testing.T) {
// 		service, mockRepo, _ := setupServiceTest(t)
// 		mockRepo.EXPECT().RemoveLike(ctxWithNoToken, int64(1), int64(123)).Return(nil)
// 		err := service.UnlikeDocument(ctxWithNoToken, 1, 123)
// 		assert.NoError(t, err)
// 	})

// 	t.Run("CreateComment", func(t *testing.T) {
// 		service, mockRepo, _ := setupServiceTest(t)
// 		comment := models.Comment{DocumentID: 1, UserID: 123, Text: "hello"}
// 		mockRepo.EXPECT().AddComment(ctxWithNoToken, comment).Return(int64(99), nil)
// 		commentID, err := service.CreateComment(ctxWithNoToken, comment)
// 		assert.NoError(t, err)
// 		assert.Equal(t, int64(99), commentID)
// 	})

// 	t.Run("RemoveComment - Success", func(t *testing.T) {
// 		service, mockRepo, _ := setupServiceTest(t)
// 		mockRepo.EXPECT().DeleteComment(ctxWithNoToken, int64(1), int64(123)).Return(nil)
// 		err := service.RemoveComment(ctxWithNoToken, 1, 123)
// 		assert.NoError(t, err)
// 	})

// 	t.Run("RemoveComment - Forbidden", func(t *testing.T) {
// 		service, mockRepo, _ := setupServiceTest(t)
// 		mockRepo.EXPECT().DeleteComment(ctxWithNoToken, int64(1), int64(123)).Return(repository.ErrForbidden)
// 		err := service.RemoveComment(ctxWithNoToken, 1, 123)
// 		assert.ErrorIs(t, err, repository.ErrForbidden)
// 	})

// 	t.Run("MarkAsRead", func(t *testing.T) {
// 		service, mockRepo, _ := setupServiceTest(t)
// 		mockRepo.EXPECT().AddReadStatus(ctxWithNoToken, int64(1), int64(123)).Return(nil)
// 		err := service.MarkAsRead(ctxWithNoToken, 1, 123)
// 		assert.NoError(t, err)
// 	})
// }

// func TestInteractionService_GetCountsForDocuments(t *testing.T) {
// 	ctxWithNoToken := context.Background()

// 	t.Run("Success", func(t *testing.T) {
// 		service, mockRepo, _ := setupServiceTest(t)
// 		docIDs := []int64{101, 102}
// 		expectedResult := map[int64]models.InteractionCounts{
// 			101: {DocumentID: 101, LikesCount: 5},
// 		}
// 		mockRepo.EXPECT().GetInteractionCounts(ctxWithNoToken, docIDs).Return(expectedResult, nil)

// 		result, err := service.GetCountsForDocuments(ctxWithNoToken, docIDs)

// 		require.NoError(t, err)
// 		assert.Equal(t, expectedResult, result)
// 	})

// 	t.Run("Success - empty docIDs list", func(t *testing.T) {
// 		service, _, _ := setupServiceTest(t)

// 		result, err := service.GetCountsForDocuments(ctxWithNoToken, []int64{})

// 		require.NoError(t, err)
// 		assert.Empty(t, result)
// 	})

// 	t.Run("Failure - repository error", func(t *testing.T) {
// 		service, mockRepo, _ := setupServiceTest(t)
// 		docIDs := []int64{101}
// 		expectedErr := errors.New("db connection lost")
// 		mockRepo.EXPECT().GetInteractionCounts(ctxWithNoToken, docIDs).Return(nil, expectedErr)

// 		_, err := service.GetCountsForDocuments(ctxWithNoToken, docIDs)

// 		require.Error(t, err)
// 		assert.Equal(t, expectedErr, err)
// 	})
// }
