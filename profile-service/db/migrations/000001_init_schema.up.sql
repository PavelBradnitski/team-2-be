-- +migrate Up
    CREATE TABLE profile (
        id TEXT PRIMARY KEY, 
        first_name VARCHAR(255) NOT NULL,
        last_name VARCHAR(255) NOT NULL,
        avatar_url TEXT NULL 
    );