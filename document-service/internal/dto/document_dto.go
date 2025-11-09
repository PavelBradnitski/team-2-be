package dto

// ErrorResponse defines the structure for API error responses.
type ErrorResponse struct {
	Error string `json:"error" example:"Invalid document ID"`
}

// SuccessResponse defines the structure for generic success messages.
type SuccessResponse struct {
	Message string `json:"message" example:"Document updated successfully"`
}

// CreateResponse defines the structure for the response after creating a resource.
type CreateResponse struct {
	ID int64 `json:"id" example:"1"`
}

// CreateDocumentInput определяет входные данные для создания документа.
type CreateDocumentInput struct {
	Title      string   `json:"title" binding:"required" example:"Квартальный отчет"`
	CategoryID int64    `json:"categoryId" binding:"required" example:"1"`
	VisibleTo  []string `json:"visible_to" example:"Администраторы,Менеджеры"`
}

// UpdateDocumentInput определяет входные данные для полного обновления документа.
type UpdateDocumentInput struct {
	Title      string   `json:"title" binding:"required" example:"Новый квартальный отчет"`
	CategoryID int64    `json:"categoryId" binding:"required" example:"1"`
	VisibleTo  []string `json:"visible_to" example:"Администраторы"`
}

// PatchDocumentInput определяет входные данные для частичного обновления документа.
type PatchDocumentInput struct {
	Title      *string   `json:"title,omitempty" example:"Супер новый отчет"`
	CategoryID *int64    `json:"categoryId,omitempty" example:"2"`
	VisibleTo  *[]string `json:"visible_to,omitempty" example:"Администраторы"`
}

// DocumentComment определяет структуру комментария для ответа фронтенду.
type DocumentComment struct {
	ID              int64  `json:"id"`
	AuthorID        int64  `json:"authorId"`
	AuthorName      string `json:"authorName"`
	AuthorAvatarURL string `json:"authorAvatarUrl"`
	Text            string `json:"text"`
	CreatedAt       string `json:"createdAt"`
}

// DocumentResponse - это DTO, которое мы будем отправлять фронтенду.
type DocumentResponse struct {
	ID                  int64             `json:"id"`
	Title               string            `json:"title"`
	AuthorID            int64             `json:"authorId"`
	AuthorName          string            `json:"authorName"`
	AuthorAvatarURL     string            `json:"authorAvatarUrl"`
	CreatedAt           string            `json:"createdAt"`
	CategoryID          int64             `json:"categoryId"`
	CategoryName        string            `json:"categoryName"`
	VisibleTo           interface{}       `json:"visibleTo"` // Может быть строкой или массивом
	Likes               int               `json:"likes"`
	LikedBy             []int64           `json:"likedBy"`
	Comments            int               `json:"comments"`
	CommentsList        []DocumentComment `json:"commentsList"`
	ViewedBy            []int64           `json:"viewedBy"`
	ViewedByCurrentUser bool              `json:"viewedByCurrentUser"`
	FileUrl             string            `json:"fileUrl"`
	FileName            string            `json:"fileName"`
	FileSize            int64             `json:"fileSize"`
}

// DocumentListItemResponse - DTO для одного элемента в списке документов.
type DocumentListItemResponse struct {
	ID                  int64       `json:"id"`
	Title               string      `json:"title"`
	AuthorID            int64       `json:"authorId"`
	AuthorName          string      `json:"authorName"`
	AuthorAvatarURL     string      `json:"authorAvatarUrl"`
	CreatedAt           string      `json:"createdAt"`
	CategoryID          int64       `json:"categoryId" binding:"required" example:"1"`
	CategoryName        string      `json:"categoryName" binding:"required" example:"Отчеты"`
	VisibleTo           interface{} `json:"visibleTo"`
	Likes               int         `json:"likes"`
	Comments            int         `json:"comments"`
	ViewedByCurrentUser bool        `json:"viewedByCurrentUser"`
}

type ListDocumentsParams struct {
	SearchTerm *string `json:"search,omitempty"`
	CategoryID *int64  `json:"category_id,omitempty"`
	SortBy     string  `json:"sort_by,omitempty"`
	SortOrder  string  `json:"sort_order,omitempty"`
	Limit      int     `json:"limit,omitempty"`
	Cursor     int64   `json:"cursor,omitempty"`
}

type ListDocumentsResponse struct {
	Data       []DocumentListItemResponse `json:"data"`
	NextCursor int64                      `json:"nextCursor"`
	HasMore    bool                       `json:"hasMore"`
}
