package repository

import (
	"context"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/interaction-service/internal/models"
)

// InteractionRepository определяет методы для взаимодействия с хранилищем данных.
type InteractionRepository interface {
	AddLike(ctx context.Context, documentID, userID int64) (bool, error)
	RemoveLike(ctx context.Context, documentID, userID int64) error
	AddComment(ctx context.Context, comment models.Comment) (int64, error)
	DeleteComment(ctx context.Context, commentID, userID int64) error
	AddReadStatus(ctx context.Context, documentID, userID int64) error
	GetInteractionCounts(ctx context.Context, documentIDs []int64) (map[int64]models.InteractionCounts, error)
	GetCommentsByDocumentID(ctx context.Context, documentID int64, limit, offset int) ([]models.Comment, error)
	GetReadByUsers(ctx context.Context, documentID int64, limit, offset int) ([]models.ReadStatus, error)
	GetInteractionData(ctx context.Context, documentIDs []int64, currentUserID int64) (map[int64]models.InteractionData, error)
}
