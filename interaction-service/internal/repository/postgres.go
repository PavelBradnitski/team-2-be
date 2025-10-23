package repository

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/interaction-service/internal/models"
)

// ErrNotFound означает, что запрашиваемый ресурс не найден в хранилище.
var ErrNotFound = errors.New("requested item not found")

// ErrForbidden означает, что у пользователя нет прав на выполнение действия.
var ErrForbidden = errors.New("user does not have permission for this action")

type postgresRepository struct {
	db *pgxpool.Pool
}

// NewPostgresRepository создает новый экземпляр репозитория PostgreSQL.
func NewPostgresRepository(db *pgxpool.Pool) InteractionRepository {
	return &postgresRepository{db: db}
}

func (r *postgresRepository) AddLike(ctx context.Context, documentID, userID int64) (bool, error) {
	query := "INSERT INTO likes (document_id, user_id) VALUES ($1, $2) ON CONFLICT (document_id, user_id) DO NOTHING"

	cmdTag, err := r.db.Exec(ctx, query, documentID, userID)
	if err != nil {
		return false, err
	}

	return cmdTag.RowsAffected() > 0, nil
}

func (r *postgresRepository) RemoveLike(ctx context.Context, documentID, userID int64) error {
	query := "DELETE FROM likes WHERE document_id = $1 AND user_id = $2"

	cmdTag, err := r.db.Exec(ctx, query, documentID, userID)
	if err != nil {
		return fmt.Errorf("ошибка при удалении лайка: %w", err)
	}

	// Если ни одна строка не была затронута, значит, такого лайка не существовало.
	if cmdTag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *postgresRepository) AddComment(ctx context.Context, comment models.Comment) (int64, error) {
	query := "INSERT INTO comments (document_id, user_id, text) VALUES ($1, $2, $3) RETURNING id"
	var id int64
	err := r.db.QueryRow(ctx, query, comment.DocumentID, comment.UserID, comment.Text).Scan(&id)
	return id, err
}

// DeleteComment удаляет комментарий, предварительно проверяя его существование и владельца.
func (r *postgresRepository) DeleteComment(ctx context.Context, commentID, requestingUserID int64) error {
	var authorID int64
	queryGetAuthor := "SELECT user_id FROM comments WHERE id = $1"

	err := r.db.QueryRow(ctx, queryGetAuthor, commentID).Scan(&authorID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return ErrNotFound
		}
		return fmt.Errorf("ошибка при поиске комментария: %w", err)
	}

	// Сравниваем автора комментария с ID пользователя, который пытается его удалить.
	if authorID != requestingUserID {
		log.Printf("Author %v\n", authorID)
		log.Printf("requestUserID %v\n", requestingUserID)
		return ErrForbidden
	}

	queryDelete := "DELETE FROM comments WHERE id = $1"
	_, err = r.db.Exec(ctx, queryDelete, commentID)
	if err != nil {
		return fmt.Errorf("ошибка при удалении комментария: %w", err)
	}

	return nil
}

// todo: добавить проверку на повторное добавление
func (r *postgresRepository) AddReadStatus(ctx context.Context, documentID, userID int64) error {
	query := "INSERT INTO read_statuses (document_id, user_id) VALUES ($1, $2) ON CONFLICT (document_id, user_id) DO NOTHING"
	_, err := r.db.Exec(ctx, query, documentID, userID)
	return err
}

func (r *postgresRepository) GetCommentsByDocumentID(ctx context.Context, documentID int64, limit, offset int) ([]models.Comment, error) {
	query := `
        SELECT id, document_id, user_id, text, created_at FROM comments
        WHERE document_id = $1
        ORDER BY created_at DESC
        LIMIT $2 OFFSET $3`

	rows, err := r.db.Query(ctx, query, documentID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("ошибка при запросе комментариев: %w", err)
	}
	defer rows.Close()

	var comments []models.Comment
	for rows.Next() {
		var c models.Comment
		if err := rows.Scan(&c.ID, &c.DocumentID, &c.UserID, &c.Text, &c.CreatedAt); err != nil {
			return nil, fmt.Errorf("ошибка при сканировании комментария: %w", err)
		}
		comments = append(comments, c)
	}

	return comments, nil
}

func (r *postgresRepository) GetReadByUsers(ctx context.Context, documentID int64, limit, offset int) ([]models.ReadStatus, error) {
	query := `
        SELECT id, document_id, user_id, created_at FROM read_statuses
        WHERE document_id = $1
        ORDER BY created_at DESC
        LIMIT $2 OFFSET $3`

	rows, err := r.db.Query(ctx, query, documentID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("ошибка при запросе статусов ознакомления: %w", err)
	}
	defer rows.Close()

	var statuses []models.ReadStatus
	for rows.Next() {
		var s models.ReadStatus
		if err := rows.Scan(&s.ID, &s.DocumentID, &s.UserID, &s.CreatedAt); err != nil {
			return nil, fmt.Errorf("ошибка при сканировании статуса ознакомления: %w", err)
		}
		statuses = append(statuses, s)
	}

	return statuses, nil
}

// GetInteractionCounts выполняет агрегированный запрос для получения количества
// лайков, комментариев и ознакомлений для списка ID документов.
func (r *postgresRepository) GetInteractionCounts(ctx context.Context, documentIDs []int64) (map[int64]models.InteractionCounts, error) {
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
		return nil, fmt.Errorf("ошибка при выполнении запроса к БД: %w", err)
	}
	defer rows.Close()

	countsMap := make(map[int64]models.InteractionCounts)
	for rows.Next() {
		var counts models.InteractionCounts
		if err := rows.Scan(&counts.DocumentID, &counts.LikesCount, &counts.CommentsCount, &counts.ReadStatusCount); err != nil {
			return nil, fmt.Errorf("ошибка при сканировании результата: %w", err)
		}
		countsMap[counts.DocumentID] = counts
	}

	return countsMap, nil
}

func (r *postgresRepository) GetInteractionData(ctx context.Context, documentIDs []int64, currentUserID int64) (map[int64]models.InteractionData, error) {
	query := `
        SELECT
            d.id AS document_id,
            COALESCE(l.likes_count, 0) AS likes_count,
            COALESCE(l.liked_by, '{}'::bigint[]) AS liked_by,
            COALESCE(c.comments_count, 0) AS comments_count,
            COALESCE(rs.viewed_by, '{}'::bigint[]) AS viewed_by,
            COALESCE(rs.is_viewed_by_current_user, false) AS is_viewed_by_current_user
        FROM
            unnest($1::bigint[]) AS d(id)
        LEFT JOIN (
            SELECT
                document_id,
                count(*) AS likes_count,
                array_agg(user_id) AS liked_by
            FROM likes
            GROUP BY document_id
        ) AS l ON d.id = l.document_id
        LEFT JOIN (
            SELECT
                document_id,
                count(*) AS comments_count
            FROM comments
            GROUP BY document_id
        ) AS c ON d.id = c.document_id
        LEFT JOIN (
            SELECT
                document_id,
                array_agg(user_id) AS viewed_by,
                bool_or(user_id = $2) AS is_viewed_by_current_user
            FROM read_statuses
            GROUP BY document_id
        ) AS rs ON d.id = rs.document_id;
    `

	rows, err := r.db.Query(ctx, query, documentIDs, currentUserID)
	if err != nil {
		return nil, fmt.Errorf("ошибка при выполнении запроса на получение данных о взаимодействиях: %w", err)
	}
	defer rows.Close()

	dataMap := make(map[int64]models.InteractionData)
	for rows.Next() {
		var data models.InteractionData
		if err := rows.Scan(
			&data.DocumentID,
			&data.Likes,
			&data.LikedBy,
			&data.CommentsCount,
			&data.ViewedBy,
			&data.IsViewedByCurrentUser,
		); err != nil {
			return nil, fmt.Errorf("ошибка при сканировании данных о взаимодействиях: %w", err)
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
				CommentsCount:         0,
				ViewedBy:              []int64{},
				IsViewedByCurrentUser: false,
			}
		}
	}

	return dataMap, nil
}
