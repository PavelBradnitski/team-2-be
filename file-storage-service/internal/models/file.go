package models

import (
	"time"

	"github.com/google/uuid"
)

// File представляет метаданные файла, хранящиеся в базе данных.
type File struct {
	ID           uuid.UUID `json:"id"`
	OriginalName string    `json:"original_name"`
	StoredName   string    `json:"-"` // Не отдаем наружу в JSON
	FilePath     string    `json:"-"` // Не отдаем наружу в JSON
	MIMEType     string    `json:"mime_type"`
	SizeBytes    int64     `json:"size_bytes"`
	CreatedAt    time.Time `json:"created_at"`
}
