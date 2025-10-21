package models

import "time"

// Comment представляет комментарий к документу.
type Comment struct {
	ID         int64     `json:"id" db:"id"`
	DocumentID int64     `json:"document_id" db:"document_id"`
	UserID     int64     `json:"user_id" db:"user_id"`
	Text       string    `json:"text" db:"text"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

// CreateCommentRequest представляет тело запроса на создание комментария.
type CreateCommentRequest struct {
	Text string `json:"text" binding:"required,max=999"`
}

// InteractionCounts представляет агрегированное количество взаимодействий.
type InteractionCounts struct {
	DocumentID      int64 `json:"document_id"`
	LikesCount      int   `json:"likes_count"`
	CommentsCount   int   `json:"comments_count"`
	ReadStatusCount int   `json:"read_status_count"`
}

// ReadStatus представляет запись об ознакомлении пользователя с документом.
type ReadStatus struct {
	ID         int64     `db:"id"`
	DocumentID int64     `db:"document_id"`
	UserID     int64     `db:"user_id"`
	CreatedAt  time.Time `db:"created_at"`
}

// AuthorInfo представляет публичную информацию об авторе.
// Сейчас мы заполняем только ID. Остальные поля будут добавлены после интеграции с profile-service.
type AuthorInfo struct {
	ID        int64  `json:"id"`
	FirstName string `json:"first_name,omitempty"`
	LastName  string `json:"last_name,omitempty"`
	AvatarURL string `json:"avatar_url,omitempty"`
}

// CommentResponse представляет собой комментарий в формате ответа API.
type CommentResponse struct {
	ID        int64      `json:"id"`
	Text      string     `json:"text"`
	CreatedAt time.Time  `json:"created_at"`
	Author    AuthorInfo `json:"author"`
}

// InteractionData представляет собой полную сводку по взаимодействиям с документом.
type InteractionData struct {
	DocumentID            int64   `json:"document_id"`
	Likes                 int     `json:"likes"`
	LikedBy               []int64 `json:"liked_by"`
	CommentsCount         int     `json:"comments_count"`
	ViewedBy              []int64 `json:"viewed_by"`
	IsViewedByCurrentUser bool    `json:"is_viewed_by_current_user"`
}
