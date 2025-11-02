package service

import (
	"context"
	"fmt"
	"log/slog"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/interaction-service/internal/clients"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/interaction-service/internal/contextkeys"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/interaction-service/internal/models"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/interaction-service/internal/repository"
)

// InteractionService определяет методы бизнес-логики.
type InteractionService interface {
	LikeDocument(ctx context.Context, documentID, userID int64) (bool, error)
	UnlikeDocument(ctx context.Context, documentID, userID int64) error
	CreateComment(ctx context.Context, comment models.Comment) (int64, error)
	RemoveComment(ctx context.Context, commentID, userID int64) error
	MarkAsRead(ctx context.Context, documentID, userID int64) error
	GetCountsForDocuments(ctx context.Context, documentIDs []int64) (map[int64]models.InteractionCounts, error)
	ListComments(ctx context.Context, documentID int64, limit, offset int) ([]models.CommentResponse, error)
	ListReadByUsers(ctx context.Context, documentID int64, limit, offset int) ([]models.AuthorInfo, error)
	GetInteractionData(ctx context.Context, documentIDs []int64, currentUserID int64) (map[int64]models.InteractionData, error)
}

type interactionService struct {
	repo          repository.InteractionRepository
	profileClient *clients.ProfileServiceClient
	log           *slog.Logger
}

// NewInteractionService создает новый экземпляр сервиса.
func NewInteractionService(repo repository.InteractionRepository, profileClient *clients.ProfileServiceClient, log *slog.Logger) InteractionService {
	return &interactionService{
		repo:          repo,
		profileClient: profileClient,
		log:           log,
	}
}

func (s *interactionService) LikeDocument(ctx context.Context, documentID, userID int64) (bool, error) {
	return s.repo.AddLike(ctx, documentID, userID)
}

func (s *interactionService) UnlikeDocument(ctx context.Context, documentID, userID int64) error {
	return s.repo.RemoveLike(ctx, documentID, userID)
}

func (s *interactionService) CreateComment(ctx context.Context, comment models.Comment) (int64, error) {
	return s.repo.AddComment(ctx, comment)
}

func (s *interactionService) RemoveComment(ctx context.Context, commentID, userID int64) error {
	return s.repo.DeleteComment(ctx, commentID, userID)
}

func (s *interactionService) MarkAsRead(ctx context.Context, documentID, userID int64) error {
	return s.repo.AddReadStatus(ctx, documentID, userID)
}

func (s *interactionService) GetCountsForDocuments(ctx context.Context, documentIDs []int64) (map[int64]models.InteractionCounts, error) {
	if len(documentIDs) == 0 {
		return make(map[int64]models.InteractionCounts), nil
	}
	return s.repo.GetInteractionCounts(ctx, documentIDs)
}

func (s *interactionService) ListComments(ctx context.Context, documentID int64, limit, offset int) ([]models.CommentResponse, error) {
	const op = "service.ListComments"
	log := s.log.With(slog.String("op", op))

	authToken, err := getTokenFromCtx(ctx)
	if err != nil {
		log.Error("cannot get auth token from context", slog.Any("error", err))
		return nil, err
	}

	comments, err := s.repo.GetCommentsByDocumentID(ctx, documentID, limit, offset)
	if err != nil {
		return nil, err
	}

	if len(comments) == 0 {
		return []models.CommentResponse{}, nil
	}

	authorIDs := make([]int64, 0, len(comments))
	for _, c := range comments {
		authorIDs = append(authorIDs, c.UserID)
	}

	profiles, err := s.profileClient.GetProfilesByIDs(ctx, authorIDs, authToken)
	if err != nil {
		// Не возвращаем ошибку, а работаем с тем, что есть (graceful degradation)
		log.Warn("failed to get profiles for comments, returning partial data", slog.Any("error", err))
	}

	response := make([]models.CommentResponse, len(comments))
	for i, c := range comments {
		author := models.AuthorInfo{ID: c.UserID}
		if profile, ok := profiles[c.UserID]; ok {
			author.FirstName = profile.FirstName
			author.LastName = profile.LastName
			author.AvatarURL = profile.AvatarURL
		}
		response[i] = models.CommentResponse{
			ID:        c.ID,
			Text:      c.Text,
			CreatedAt: c.CreatedAt,
			Author:    author,
		}
	}
	return response, nil
}

func (s *interactionService) ListReadByUsers(ctx context.Context, documentID int64, limit, offset int) ([]models.AuthorInfo, error) {
	const op = "service.ListReadByUsers"
	log := s.log.With(slog.String("op", op))

	authToken, err := getTokenFromCtx(ctx)
	if err != nil {
		log.Error("cannot get auth token from context", slog.Any("error", err))
		return nil, err
	}

	statuses, err := s.repo.GetReadByUsers(ctx, documentID, limit, offset)
	if err != nil {
		return nil, err
	}

	if len(statuses) == 0 {
		return []models.AuthorInfo{}, nil
	}

	userIDs := make([]int64, 0, len(statuses))
	for _, status := range statuses {
		userIDs = append(userIDs, status.UserID)
	}

	profiles, err := s.profileClient.GetProfilesByIDs(ctx, userIDs, authToken)
	if err != nil {
		log.Warn("failed to get profiles for read statuses, returning partial data", slog.Any("error", err))
	}

	response := make([]models.AuthorInfo, len(statuses))
	for i, status := range statuses {
		author := models.AuthorInfo{ID: status.UserID} // Фоллбэк
		if profile, ok := profiles[status.UserID]; ok {
			author.FirstName = profile.FirstName
			author.LastName = profile.LastName
			author.AvatarURL = profile.AvatarURL
		}
		response[i] = author
	}
	return response, nil
}

func (s *interactionService) GetInteractionData(ctx context.Context, documentIDs []int64, currentUserID int64) (map[int64]models.InteractionData, error) {
	const op = "service.GetInteractionData"
	log := s.log.With(slog.String("op", op))

	authToken, err := getTokenFromCtx(ctx)
	if err != nil {
		log.Error("cannot get auth token from context", slog.Any("error", err))
		return nil, err
	}

	dataMap, err := s.repo.GetInteractionData(ctx, documentIDs, currentUserID)
	if err != nil {
		return nil, err
	}

	allUserIDs := make(map[int64]struct{})
	for _, data := range dataMap {
		for _, comment := range data.Comments {
			allUserIDs[comment.Author.ID] = struct{}{}
		}
	}

	if len(allUserIDs) == 0 {
		return dataMap, nil
	}

	uniqueUserIDs := make([]int64, 0, len(allUserIDs))
	for id := range allUserIDs {
		uniqueUserIDs = append(uniqueUserIDs, id)
	}

	profiles, err := s.profileClient.GetProfilesByIDs(ctx, uniqueUserIDs, authToken)
	if err != nil {
		log.Warn("failed to get profiles for interaction data comments, returning partial data", slog.Any("error", err))
	}

	// Обогащаем комментарии в каждой записи
	for docID, data := range dataMap {
		enrichedComments := make([]models.CommentResponse, len(data.Comments))
		for i, comment := range data.Comments {
			author := models.AuthorInfo{ID: comment.Author.ID}
			if profile, ok := profiles[comment.Author.ID]; ok {
				author.FirstName = profile.FirstName
				author.LastName = profile.LastName
				author.AvatarURL = profile.AvatarURL
			}
			enrichedComments[i] = models.CommentResponse{
				ID:        comment.ID,
				Text:      comment.Text,
				CreatedAt: comment.CreatedAt,
				Author:    author,
			}
		}
		data.Comments = enrichedComments
		dataMap[docID] = data
	}

	return dataMap, nil
}

// Вспомогательная функция для извлечения токена из контекста
func getTokenFromCtx(ctx context.Context) (string, error) {
	authToken, ok := ctx.Value(contextkeys.AuthTokenKey).(string)
	if !ok || authToken == "" {
		return "", fmt.Errorf("auth token not found in context")
	}
	return authToken, nil
}
