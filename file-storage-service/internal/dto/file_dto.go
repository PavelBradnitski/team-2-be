package dto

import (
	"time"

	"github.com/google/uuid"
)

// FileUploadResponse это DTO для ответа на успешную загрузку файла.
type FileUploadResponse struct {
	ID           uuid.UUID `json:"id" example:"a1b2c3d4-e5f6-7890-1234-567890abcdef"`
	OriginalName string    `json:"original_name" example:"document.pdf"`
	MIMEType     string    `json:"mime_type" example:"application/pdf"`
	SizeBytes    int64     `json:"size_bytes" example:"102400"`
	CreatedAt    time.Time `json:"created_at" example:"2025-10-22T15:04:05Z"`
}

// ErrorResponse используется для стандартных сообщений об ошибках
type ErrorResponse struct {
	Error string `json:"error" example:"Сообщение об ошибке"`
}

// SuccessMessage используется для стандартных сообщений об успехе
type SuccessMessage struct {
	Message string `json:"message" example:"Действие выполнено успешно"`
}

// FileDisplayInfo используется для ответа на получение ссылки на файл.
type FileDisplayInfo struct {
	URL      string `json:"url" example:"http://localhost:9000/documents/a1b2c3d4-e5f6-7890-1234-567890abcdef.pdf?X-Amz-Signature=..."`
	FileName string `json:"file_name" example:"My Important Document.pdf"`
	FileSize int64  `json:"file_size" example:"256000"`
}
