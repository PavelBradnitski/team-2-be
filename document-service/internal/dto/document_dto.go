package dto

// CreateDocumentInput определяет входные данные для создания документа.
type CreateDocumentInput struct {
	Title     string   `json:"title" binding:"required" example:"Квартальный отчет"`
	Category  string   `json:"category" binding:"required" example:"Отчеты"`
	VisibleTo []string `json:"visible_to" example:"Администраторы,Менеджеры"`
}

// UpdateDocumentInput определяет входные данные для полного обновления документа.
type UpdateDocumentInput struct {
	Title     string   `json:"title" binding:"required" example:"Новый квартальный отчет"`
	Category  string   `json:"category" binding:"required" example:"Архивные отчеты"`
	VisibleTo []string `json:"visible_to" example:"Администраторы"`
}

// PatchDocumentInput определяет входные данные для частичного обновления документа.
type PatchDocumentInput struct {
	Title     *string   `json:"title,omitempty" example:"Супер новый отчет"`
	Category  *string   `json:"category,omitempty" example:"Секретные отчеты"`
	VisibleTo *[]string `json:"visible_to,omitempty" example:"Администраторы"`
}
