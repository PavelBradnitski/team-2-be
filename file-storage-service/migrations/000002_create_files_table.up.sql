-- Apply migration
CREATE TABLE IF NOT EXISTS files (
    id UUID PRIMARY KEY,
    original_name VARCHAR(255) NOT NULL,
    stored_name VARCHAR(255) NOT NULL UNIQUE,
    file_path VARCHAR(255) NOT NULL, -- В контексте MinIO, это будет имя объекта (object name)
    mime_type VARCHAR(100) NOT NULL,
    size_bytes BIGINT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Добавляем индексы для полей, по которым возможен поиск
CREATE INDEX IF NOT EXISTS idx_files_created_at ON files (created_at);