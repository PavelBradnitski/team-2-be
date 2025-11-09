package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/models"
)

// ErrNotFound - стандартная ошибка для случаев, когда запись не найдена в хранилище.
var ErrNotFound = errors.New("запись не найдена")

// UserFilter определяет параметры для фильтрации и пагинации списка пользователей.
type UserFilter struct {
	Search     *string // Поиск по строке
	Limit      int     // Количество записей для загрузки
	Cursor     int64   // ID пользователя, после которого нужно начать выборку (для курсорной пагинации)
	ProfileIDs []int64
}

// UserRepository определяет методы для взаимодействия с хранилищем пользователей.
type UserRepository interface {
	BeginTx(ctx context.Context) (pgx.Tx, error)
	CreateInTx(ctx context.Context, tx pgx.Tx, user *models.User) error
	FindByEmail(ctx context.Context, email string) (*models.User, error)
	List(ctx context.Context, filter UserFilter) ([]models.User, error)
	Update(ctx context.Context, user *models.User) error
	FindByID(ctx context.Context, id int64) (*models.User, error)
	FindProfileIDsByUserIDs(ctx context.Context, userIDs []int64) (map[int64]int64, error)
}
