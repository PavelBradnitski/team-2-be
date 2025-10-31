package db

import (
	"database/sql"
	"log"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// Подключение к БД
func InitDB(dataSourceName string) *sql.DB {
	db, err := sql.Open("pgx", dataSourceName)
	if err != nil {
		log.Fatalf("Ошибка подключения к базе данных: %v", err)
	}

	if err = db.Ping(); err != nil {
		log.Fatalf("Не удалось проверить соединение с базой данных: %v", err)
	}

	log.Println("Успешное подключение к PostgreSQL!")
	return db
}
