package service

import (
	"context"
	"log/slog"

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
	ListComments(ctx context.Context, documentID int64, limit, offset int) ([]models.Comment, error)
	ListReadByUsers(ctx context.Context, documentID int64, limit, offset int) ([]models.ReadStatus, error)
	GetInteractionDataForDocuments(ctx context.Context, documentIDs []int64, currentUserID int64) (map[int64]models.InteractionData, error)
}

type interactionService struct {
	repo repository.InteractionRepository
	log  *slog.Logger
}

// NewInteractionService создает новый экземпляр сервиса.
func NewInteractionService(repo repository.InteractionRepository, log *slog.Logger) InteractionService {
	return &interactionService{repo: repo, log: log}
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

func (s *interactionService) ListComments(ctx context.Context, documentID int64, limit, offset int) ([]models.Comment, error) {
	// В будущем здесь будет логика по обогащению данных из profile-service
	return s.repo.GetCommentsByDocumentID(ctx, documentID, limit, offset)
}

func (s *interactionService) ListReadByUsers(ctx context.Context, documentID int64, limit, offset int) ([]models.ReadStatus, error) {
	// В будущем здесь будет логика по обогащению данных из profile-service
	return s.repo.GetReadByUsers(ctx, documentID, limit, offset)
}

func (s *interactionService) GetInteractionDataForDocuments(ctx context.Context, documentIDs []int64, currentUserID int64) (map[int64]models.InteractionData, error) {
	if len(documentIDs) == 0 {
		return make(map[int64]models.InteractionData), nil
	}
	return s.repo.GetInteractionData(ctx, documentIDs, currentUserID)
}
