package models

import (
	"time"
)
 
// Document представляет модель документа в системе.
type Document struct {
	ID        int64          `json:"id" example:"1"`
	Title     string         `json:"title" example:"Квартальный отчет"`
	AuthorID  int64          `json:"author_id" example:"101"`
	Category  string         `json:"category" example:"Отчеты"`
	VisibleTo []string `json:"visible_to" gorm:"type:text[]" swaggertype:"array,string" example:"Администраторы,Менеджеры"`
	FileID    string         `json:"file_id" example:"5062efc7-8feb-403e-8812-f59dd10d504a"`
	CreatedAt time.Time      `json:"created_at" example:"2025-10-16T15:04:05Z"`
}
 