-- Создаем кастомные типы для ролей и статусов
CREATE TYPE user_role AS ENUM ('admin', 'hr', 'manager', 'specialist');
CREATE TYPE user_status AS ENUM ('PendingConfirmation', 'Confirmed');

-- Создаем таблицу пользователей
CREATE TABLE IF NOT EXISTS users (
    id            BIGSERIAL PRIMARY KEY,
    profile_id    BIGINT NOT NULL, 
    email         VARCHAR(250) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    role          user_role NOT NULL,
    status        user_status NOT NULL,
    created_at    TIMESTAMP WITH TIME ZONE NOT NULL,
    updated_at    TIMESTAMP WITH TIME ZONE NOT NULL,
    CONSTRAINT fk_users_profile FOREIGN KEY (profile_id) REFERENCES profiles(id) ON DELETE CASCADE
);

-- Индекс для быстрого поиска по email
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);

-- Добавляем первого администратора
INSERT INTO users (profile_id, email, password_hash, role, status, created_at, updated_at)
VALUES (
    1,
    'admin@example.com',
    '$2a$10$KtgwjGDg0XAQZ/X2KNP0u.TZjgqLbACcmVl6hXQWZgjwkaPhjOT0K',
    'admin',
    'Confirmed',
    NOW(),
    NOW()
);