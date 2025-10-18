CREATE TABLE IF NOT EXISTS documents (
    id           BIGSERIAL PRIMARY KEY,
    title        VARCHAR(255) NOT NULL,
    author_id    BIGINT NOT NULL,
    category     VARCHAR(100) NOT NULL,
    visible_to   TEXT[] NOT NULL DEFAULT '{}',
    file_id      UUID NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_documents_author FOREIGN KEY (author_id) REFERENCES users(id) ON DELETE CASCADE, 
    CONSTRAINT fk_documents_file FOREIGN KEY (file_id) REFERENCES files(id) ON DELETE RESTRICT   
);

CREATE INDEX IF NOT EXISTS idx_documents_author_id ON documents(author_id);
CREATE INDEX IF NOT EXISTS idx_documents_file_id ON documents(file_id);