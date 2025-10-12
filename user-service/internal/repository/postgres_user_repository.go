package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/models"
)

// PostgresUserRepository - реализация UserRepository для PostgreSQL.
type PostgresUserRepository struct {
	db *pgxpool.Pool
}

// NewPostgresUserRepository создает новый экземпляр репозитория.
func NewPostgresUserRepository(db *pgxpool.Pool) *PostgresUserRepository {
	return &PostgresUserRepository{
		db: db,
	}
}

// Create сохраняет нового пользователя в базе данных.
func (r *PostgresUserRepository) Create(ctx context.Context, user *models.User) error {
	sql := `
        INSERT INTO users (first_name, last_name, email, password_hash, role, status, created_at, updated_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
        RETURNING id
    `
	err := r.db.QueryRow(ctx, sql,
		user.FirstName,
		user.LastName,
		user.Email,
		user.PasswordHash,
		user.Role,
		user.Status,
		user.CreatedAt,
		user.UpdatedAt,
	).Scan(&user.ID)

	if err != nil {
		// Здесь можно добавить проверку на specific postgres errors,
		// например, на нарушение unique constraint для email.
		return fmt.Errorf("не удалось выполнить запрос на создание пользователя: %w", err)
	}

	return nil
}

// FindByEmail находит пользователя по его email.
func (r *PostgresUserRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	sql := `
        SELECT id, first_name, last_name, email, password_hash, role, status, created_at, updated_at
        FROM users
        WHERE email = $1
    `
	var user models.User

	err := r.db.QueryRow(ctx, sql, email).Scan(
		&user.ID,
		&user.FirstName,
		&user.LastName,
		&user.Email,
		&user.PasswordHash,
		&user.Role,
		&user.Status,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("не удалось выполнить запрос на поиск пользователя по email: %w", err)
	}

	return &user, nil
}

// List возвращает список пользователей с учетом фильтрации и пагинации.
func (r *PostgresUserRepository) List(ctx context.Context, filter UserFilter) ([]models.User, error) {
	var queryBuilder strings.Builder
	queryBuilder.WriteString(`
        SELECT id, first_name, last_name, email, role, status, created_at, updated_at
        FROM users
    `)

	args := make([]interface{}, 0)
	argId := 1

	// Динамически добавляем условие WHERE, если есть поисковый запрос
	if filter.Search != nil && *filter.Search != "" {
		// PostgreSQL не поддерживает ILIKE для числовых типов, поэтому кастуем id к text
		queryBuilder.WriteString(fmt.Sprintf(`
            WHERE (first_name ILIKE $%d OR last_name ILIKE $%d OR email ILIKE $%d OR id::text ILIKE $%d)
        `, argId, argId, argId, argId))
		// Для ILIKE нужно обернуть строку в %
		args = append(args, "%"+*filter.Search+"%")
		argId++
	}

	// Добавляем сортировку для консистентного результата
	queryBuilder.WriteString(" ORDER BY id ASC")

	// Добавляем пагинацию
	if filter.Limit > 0 {
		queryBuilder.WriteString(fmt.Sprintf(" LIMIT $%d", argId))
		args = append(args, filter.Limit)
		argId++
	}
	if filter.Offset > 0 {
		queryBuilder.WriteString(fmt.Sprintf(" OFFSET $%d", argId))
		args = append(args, filter.Offset)
		argId++
	}

	rows, err := r.db.Query(ctx, queryBuilder.String(), args...)
	if err != nil {
		return nil, fmt.Errorf("не удалось выполнить запрос на получение списка пользователей: %w", err)
	}
	defer rows.Close()

	users := make([]models.User, 0)
	for rows.Next() {
		var user models.User
		if err := rows.Scan(
			&user.ID,
			&user.FirstName,
			&user.LastName,
			&user.Email,
			&user.Role,
			&user.Status,
			&user.CreatedAt,
			&user.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("не удалось просканировать строку пользователя: %w", err)
		}
		users = append(users, user)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("ошибка при итерации по списку пользователей: %w", err)
	}

	return users, nil
}

// FindByID находит пользователя по его ID.
func (r *PostgresUserRepository) FindByID(ctx context.Context, id int64) (*models.User, error) {
	sql := `
        SELECT id, first_name, last_name, email, password_hash, role, status, created_at, updated_at
        FROM users
        WHERE id = $1
    `
	var user models.User

	err := r.db.QueryRow(ctx, sql, id).Scan(
		&user.ID, &user.FirstName, &user.LastName, &user.Email,
		&user.PasswordHash, &user.Role, &user.Status, &user.CreatedAt, &user.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("не удалось выполнить запрос на поиск пользователя по id: %w", err)
	}

	return &user, nil
}

// Update обновляет данные пользователя в базе данных.
func (r *PostgresUserRepository) Update(ctx context.Context, user *models.User) error {
	sql := `
		UPDATE users
		SET 
			first_name = $1, 
			last_name = $2, 
			role = $3, 
			status = $4, 
			password_hash = $5, 
			updated_at = $6
		WHERE id = $7
	`
	commandTag, err := r.db.Exec(ctx, sql,
		user.FirstName,
		user.LastName,
		user.Role,
		user.Status,
		user.PasswordHash,
		user.UpdatedAt,
		user.ID,
	)

	if err != nil {
		return fmt.Errorf("не удалось выполнить запрос на обновление пользователя: %w", err)
	}

	if commandTag.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}
