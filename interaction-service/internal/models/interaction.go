package models

import "time"

// Comment представляет комментарий к документу. (Внутренняя модель, без изменений)
type Comment struct {
	ID         int64     `json:"id" db:"id"`
	DocumentID int64     `json:"document_id" db:"document_id"`
	UserID     int64     `json:"user_id" db:"user_id"`
	Text       string    `json:"text" db:"text"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

// CommentResponse представляет собой комментарий в формате ответа API.
type CommentResponse struct {
	ID        int64      `json:"id" example:"1"`
	Text      string     `json:"text" example:"This is a great document!"`
	CreatedAt time.Time  `json:"created_at" example:"2025-10-21T15:04:05Z"`
	Author    AuthorInfo `json:"author"`
}

// CreateCommentRequest представляет тело запроса на создание комментария.
type CreateCommentRequest struct {
	Text string `json:"text" binding:"required,max=999" example:"This is a great document!"`
}

// InteractionCounts представляет агрегированное количество взаимодействий.
type InteractionCounts struct {
	DocumentID      int64 `json:"document_id" example:"101"`
	LikesCount      int   `json:"likes_count" example:"15"`
	CommentsCount   int   `json:"comments_count" example:"4"`
	ReadStatusCount int   `json:"read_status_count" example:"32"`
}

// ReadStatus представляет запись об ознакомлении пользователя с документом. (Внутренняя модель, без изменений)
type ReadStatus struct {
	ID         int64     `db:"id"`
	DocumentID int64     `db:"document_id"`
	UserID     int64     `db:"user_id"`
	CreatedAt  time.Time `db:"created_at"`
}

// AuthorInfo представляет публичную информацию об авторе.
type AuthorInfo struct {
	ID        int64   `json:"id" example:"123"`
	FirstName string  `json:"first_name,omitempty" example:"John"`
	LastName  string  `json:"last_name,omitempty" example:"Doe"`
	AvatarURL *string `json:"avatar_url,omitempty" example:"https://example.com/avatar.png"`
}

// InteractionData представляет собой полную сводку по взаимодействиям с документом.
type InteractionData struct {
	DocumentID            int64             `json:"document_id" example:"101"`
	Likes                 int               `json:"likes" example:"15"`
	LikedBy               []int64           `json:"liked_by" swaggertype:"array,integer" example:"123,456"`
	Comments              []CommentResponse `json:"comments"`
	ViewedBy              []int64           `json:"viewed_by" swaggertype:"array,integer" example:"123,789"`
	IsViewedByCurrentUser bool              `json:"is_viewed_by_current_user" example:"true"`
}
