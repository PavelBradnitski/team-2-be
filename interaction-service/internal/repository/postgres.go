package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/interaction-service/internal/models"
)

// ErrNotFound означает, что запрашиваемый ресурс не найден в хранилище.
var ErrNotFound = errors.New("requested item not found")

// ErrForbidden означает, что у пользователя нет прав на выполнение действия.
var ErrForbidden = errors.New("user does not have permission for this action")

type postgresRepository struct {
	db  *pgxpool.Pool
	log *slog.Logger
}

// NewPostgresRepository создает новый экземпляр репозитория PostgreSQL.
func NewPostgresRepository(db *pgxpool.Pool, log *slog.Logger) InteractionRepository {
	return &postgresRepository{db: db, log: log}
}

func (r *postgresRepository) AddLike(ctx context.Context, documentID, userID int64) (bool, error) {
	const op = "repository.AddLike"
	query := "INSERT INTO likes (document_id, user_id) VALUES ($1, $2) ON CONFLICT (document_id, user_id) DO NOTHING"

	cmdTag, err := r.db.Exec(ctx, query, documentID, userID)
	if err != nil {
		r.log.Error("failed to execute add like query", slog.String("op", op), slog.Any("error", err))
		return false, fmt.Errorf("%s: %w", op, err)
	}

	return cmdTag.RowsAffected() > 0, nil
}

func (r *postgresRepository) RemoveLike(ctx context.Context, documentID, userID int64) error {
	const op = "repository.RemoveLike"
	query := "DELETE FROM likes WHERE document_id = $1 AND user_id = $2"

	cmdTag, err := r.db.Exec(ctx, query, documentID, userID)
	if err != nil {
		r.log.Error("failed to execute remove like query", slog.String("op", op), slog.Any("error", err))
		return fmt.Errorf("%s: %w", op, err)
	}

	if cmdTag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *postgresRepository) AddComment(ctx context.Context, comment models.Comment) (int64, error) {
	const op = "repository.AddComment"
	query := "INSERT INTO comments (document_id, user_id, text) VALUES ($1, $2, $3) RETURNING id"
	var id int64
	err := r.db.QueryRow(ctx, query, comment.DocumentID, comment.UserID, comment.Text).Scan(&id)
	if err != nil {
		r.log.Error("failed to add comment", slog.String("op", op), slog.Any("error", err))
		return 0, fmt.Errorf("%s: %w", op, err)
	}
	return id, nil
}

// DeleteComment удаляет комментарий, предварительно проверяя его существование и владельца.
func (r *postgresRepository) DeleteComment(ctx context.Context, commentID, requestingUserID int64) error {
	const op = "repository.DeleteComment"
	var authorID int64
	queryGetAuthor := "SELECT user_id FROM comments WHERE id = $1"

	err := r.db.QueryRow(ctx, queryGetAuthor, commentID).Scan(&authorID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return ErrNotFound
		}
		r.log.Error("failed to scan comment author", slog.String("op", op), slog.Any("error", err), slog.Int64("comment_id", commentID))
		return fmt.Errorf("%s: %w", op, err)
	}

	if authorID != requestingUserID {
		r.log.Warn("forbidden attempt to delete a comment",
			slog.String("op", op),
			slog.Int64("requesting_user_id", requestingUserID),
			slog.Int64("actual_author_id", authorID),
			slog.Int64("comment_id", commentID),
		)
		return ErrForbidden
	}

	queryDelete := "DELETE FROM comments WHERE id = $1"
	_, err = r.db.Exec(ctx, queryDelete, commentID)
	if err != nil {
		r.log.Error("failed to execute delete comment query", slog.String("op", op), slog.Any("error", err), slog.Int64("comment_id", commentID))
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

// todo: добавить проверку на повторное добавление
func (r *postgresRepository) AddReadStatus(ctx context.Context, documentID, userID int64) error {
	const op = "repository.AddReadStatus"
	query := "INSERT INTO read_statuses (document_id, user_id) VALUES ($1, $2) ON CONFLICT (document_id, user_id) DO NOTHING"
	_, err := r.db.Exec(ctx, query, documentID, userID)
	if err != nil {
		r.log.Error("failed to add read status", slog.String("op", op), slog.Any("error", err))
		return fmt.Errorf("%s: %w", op, err)
	}
	return nil
}

func (r *postgresRepository) GetCommentsByDocumentID(ctx context.Context, documentID int64, limit, offset int) ([]models.Comment, error) {
	const op = "repository.GetCommentsByDocumentID"
	query := `SELECT id, document_id, user_id, text, created_at FROM comments WHERE document_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`

	rows, err := r.db.Query(ctx, query, documentID, limit, offset)
	if err != nil {
		r.log.Error("failed to query comments", slog.String("op", op), slog.Any("error", err))
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var comments []models.Comment
	for rows.Next() {
		var c models.Comment
		if err := rows.Scan(&c.ID, &c.DocumentID, &c.UserID, &c.Text, &c.CreatedAt); err != nil {
			r.log.Error("failed to scan comment", slog.String("op", op), slog.Any("error", err))
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		comments = append(comments, c)
	}

	return comments, nil
}

func (r *postgresRepository) GetReadByUsers(ctx context.Context, documentID int64, limit, offset int) ([]models.ReadStatus, error) {
	const op = "repository.GetReadByUsers"
	query := `SELECT id, document_id, user_id, created_at FROM read_statuses WHERE document_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`

	rows, err := r.db.Query(ctx, query, documentID, limit, offset)
	if err != nil {
		r.log.Error("failed to query read statuses", slog.String("op", op), slog.Any("error", err))
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	var statuses []models.ReadStatus
	for rows.Next() {
		var s models.ReadStatus
		if err := rows.Scan(&s.ID, &s.DocumentID, &s.UserID, &s.CreatedAt); err != nil {
			r.log.Error("failed to scan read status", slog.String("op", op), slog.Any("error", err))
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		statuses = append(statuses, s)
	}

	return statuses, nil
}

// GetInteractionCounts выполняет агрегированный запрос для получения количества
// лайков, комментариев и ознакомлений для списка ID документов.
func (r *postgresRepository) GetInteractionCounts(ctx context.Context, documentIDs []int64) (map[int64]models.InteractionCounts, error) {
	const op = "repository.GetInteractionCounts"
	query := `
        SELECT
            d.id AS document_id,
            COALESCE(l.likes_count, 0) AS likes_count,
            COALESCE(c.comments_count, 0) AS comments_count,
            COALESCE(rs.read_status_count, 0) AS read_status_count
        FROM
            unnest($1::bigint[]) AS d(id)
        LEFT JOIN
            (SELECT document_id, count(*) AS likes_count FROM likes GROUP BY document_id) AS l
            ON d.id = l.document_id
        LEFT JOIN
            (SELECT document_id, count(*) AS comments_count FROM comments GROUP BY document_id) AS c
            ON d.id = c.document_id
        LEFT JOIN
            (SELECT document_id, count(*) AS read_status_count FROM read_statuses GROUP BY document_id) AS rs
            ON d.id = rs.document_id;
    `

	rows, err := r.db.Query(ctx, query, documentIDs)
	if err != nil {
		r.log.Error("failed to query interaction counts", slog.String("op", op), slog.Any("error", err))
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	countsMap := make(map[int64]models.InteractionCounts)
	for rows.Next() {
		var counts models.InteractionCounts
		if err := rows.Scan(&counts.DocumentID, &counts.LikesCount, &counts.CommentsCount, &counts.ReadStatusCount); err != nil {
			r.log.Error("failed to scan interaction counts", slog.String("op", op), slog.Any("error", err))
			return nil, fmt.Errorf("%s: %w", op, err)
		}
		countsMap[counts.DocumentID] = counts
	}

	return countsMap, nil
}

func (r *postgresRepository) GetInteractionData(ctx context.Context, documentIDs []int64, currentUserID int64) (map[int64]models.InteractionData, error) {
	const op = "repository.GetInteractionData"
	query := `
		WITH likes_agg AS (
			SELECT
				document_id,
				count(*) AS likes_count,
				array_agg(user_id) AS liked_by
			FROM likes WHERE document_id = ANY($1::bigint[])
			GROUP BY document_id
		), comments_agg AS (
			SELECT
				document_id,
				json_agg(
					json_build_object(
						'id', c.id,
						'text', c.text,
						'created_at', c.created_at,
						'author', json_build_object('id', c.user_id)
					) ORDER BY c.created_at DESC
				) AS comments
			FROM comments c WHERE document_id = ANY($1::bigint[])
			GROUP BY document_id
		), read_statuses_agg AS (
			SELECT
				document_id,
				array_agg(user_id) AS viewed_by,
				bool_or(user_id = $2) AS is_viewed_by_current_user
			FROM read_statuses WHERE document_id = ANY($1::bigint[])
			GROUP BY document_id
		)
		SELECT
			d.id AS document_id,
			COALESCE(l.likes_count, 0) AS likes_count,
			COALESCE(l.liked_by, '{}'::bigint[]) AS liked_by,
			COALESCE(c.comments, '[]'::json) AS comments,
			COALESCE(rs.viewed_by, '{}'::bigint[]) AS viewed_by,
			COALESCE(rs.is_viewed_by_current_user, false) AS is_viewed_by_current_user
		FROM
			unnest($1::bigint[]) AS d(id)
		LEFT JOIN likes_agg l ON d.id = l.document_id
		LEFT JOIN comments_agg c ON d.id = c.document_id
		LEFT JOIN read_statuses_agg rs ON d.id = rs.document_id;
	`

	rows, err := r.db.Query(ctx, query, documentIDs, currentUserID)
	if err != nil {
		r.log.Error("failed to query interaction data", slog.String("op", op), slog.Any("error", err))
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	dataMap := make(map[int64]models.InteractionData)
	for rows.Next() {
		var data models.InteractionData
		var commentsJSON []byte
		if err := rows.Scan(
			&data.DocumentID,
			&data.Likes,
			&data.LikedBy,
			&commentsJSON,
			&data.ViewedBy,
			&data.IsViewedByCurrentUser,
		); err != nil {
			r.log.Error("failed to scan interaction data", slog.String("op", op), slog.Any("error", err))
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		if err := json.Unmarshal(commentsJSON, &data.Comments); err != nil {
			r.log.Error("failed to unmarshal comments JSON", slog.String("op", op), slog.Any("error", err))
			return nil, fmt.Errorf("%s: failed to unmarshal comments: %w", op, err)
		}

		dataMap[data.DocumentID] = data
	}

	// Убедимся, что для всех запрошенных ID есть запись в карте, даже если взаимодействий не было
	for _, docID := range documentIDs {
		if _, ok := dataMap[docID]; !ok {
			dataMap[docID] = models.InteractionData{
				DocumentID:            docID,
				Likes:                 0,
				LikedBy:               []int64{},
				Comments:              []models.CommentResponse{},
				ViewedBy:              []int64{},
				IsViewedByCurrentUser: false,
			}
		}
	}

	return dataMap, nil
}
