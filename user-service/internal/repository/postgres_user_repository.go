package repository

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/models"
)

// PostgresUserRepository - реализация UserRepository для PostgreSQL.
type PostgresUserRepository struct {
	log *slog.Logger
	db  *pgxpool.Pool
}

// NewPostgresUserRepository создает новый экземпляр репозитория.
func NewPostgresUserRepository(log *slog.Logger, db *pgxpool.Pool) *PostgresUserRepository {
	return &PostgresUserRepository{
		log: log,
		db:  db,
	}
}

// BeginTx начинает новую транзакцию.
func (r *PostgresUserRepository) BeginTx(ctx context.Context) (pgx.Tx, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		r.log.Error("Не удалось начать транзакцию", slog.Any("error", err))
		return nil, err
	}
	return tx, nil
}

// Create сохраняет нового пользователя в базе данных.
// CreateInTx сохраняет нового пользователя в базе данных ВНУТРИ транзакции.
func (r *PostgresUserRepository) CreateInTx(ctx context.Context, tx pgx.Tx, user *models.User) error {
	sql := `
        INSERT INTO users (profile_id, email, password_hash, role, status, created_at, updated_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7)
        RETURNING id
    `
	// Обратите внимание: мы используем tx.QueryRow, а не r.db.QueryRow
	err := tx.QueryRow(ctx, sql,
		user.ProfileId,
		user.Email,
		user.PasswordHash,
		user.Role,
		user.Status,
		user.CreatedAt,
		user.UpdatedAt,
	).Scan(&user.ID)

	if err != nil {
		r.log.Error(
			"Ошибка выполнения запроса на создание пользователя в транзакции",
			slog.String("sql", sql),
			slog.Any("error", err),
		)
		return fmt.Errorf("не удалось выполнить запрос на создание пользователя в транзакции: %w", err)
	}
	r.log.Debug("Пользователь успешно создан в транзакции", slog.Int64("user_id", user.ID))
	return nil
}

// FindByEmail находит пользователя по его email.
func (r *PostgresUserRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	sql := `
        SELECT id, profile_id,email, password_hash, role, status, created_at, updated_at
        FROM users
        WHERE email = $1
    `
	var user models.User

	err := r.db.QueryRow(ctx, sql, email).Scan(
		&user.ID,
		&user.ProfileId,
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
		r.log.Error(
			"Ошибка выполнения запроса на поиск пользователя по email",
			slog.String("sql", sql),
			slog.String("email", email),
			slog.Any("error", err),
		)
		return nil, fmt.Errorf("не удалось выполнить запрос на поиск пользователя: %w", err)
	}

	return &user, nil
}

// List возвращает список пользователей с учетом фильтрации и пагинации.
func (r *PostgresUserRepository) List(ctx context.Context, filter UserFilter) ([]models.User, error) {
	var queryBuilder strings.Builder
	queryBuilder.WriteString(`
        SELECT id, profile_id, email, role, status, created_at, updated_at
        FROM users
    `)

	args := make([]interface{}, 0)
	argId := 1
	whereClauses := make([]string, 0)

	if filter.Cursor > 0 {
		whereClauses = append(whereClauses, fmt.Sprintf("id > $%d", argId))
		args = append(args, filter.Cursor)
	}

	searchClauses := make([]string, 0)

	if filter.Search != nil && *filter.Search != "" {
		// Поиск по локальным полям (id, email)
		searchClauses = append(searchClauses, fmt.Sprintf("(email ILIKE $%d OR id::text ILIKE $%d)", argId, argId))
		args = append(args, "%"+*filter.Search+"%")
		argId++
	}

	if len(filter.ProfileIDs) > 0 {
		searchClauses = append(searchClauses, fmt.Sprintf("profile_id = ANY($%d)", argId))
		args = append(args, filter.ProfileIDs)
		argId++
	}

	if len(searchClauses) > 0 {
		whereClauses = append(whereClauses, "("+strings.Join(searchClauses, " OR ")+")")
	}

	if len(whereClauses) > 0 {
		queryBuilder.WriteString(" WHERE " + strings.Join(whereClauses, " AND "))
	}
	queryBuilder.WriteString(" ORDER BY id ASC")

	var queryLimit int
	if filter.Limit > 0 {
		queryLimit = filter.Limit + 1
		queryBuilder.WriteString(fmt.Sprintf(" LIMIT $%d", argId))
		args = append(args, queryLimit)
		argId++
	}

	finalQuery := queryBuilder.String()
	r.log.Debug("Выполнение запроса на получение списка пользователей", slog.String("sql", finalQuery), slog.Any("args", args))
	rows, err := r.db.Query(ctx, finalQuery, args...)
	if err != nil {
		r.log.Error(
			"Ошибка выполнения запроса на получение списка пользователей",
			slog.String("sql", finalQuery),
			slog.Any("args", args),
			slog.Any("error", err),
		)
		return nil, fmt.Errorf("не удалось выполнить запрос: %w", err)
	}
	defer rows.Close()

	// Сканирование результатов
	users := make([]models.User, 0)
	for rows.Next() {
		var user models.User
		if err := rows.Scan(
			&user.ID,
			&user.ProfileId,
			&user.Email,
			&user.Role,
			&user.Status,
			&user.CreatedAt,
			&user.UpdatedAt,
		); err != nil {
			r.log.Error("Ошибка сканирования строки пользователя", slog.Any("error", err))
			return nil, fmt.Errorf("не удалось просканировать строку: %w", err)
		}
		users = append(users, user)
	}

	if err = rows.Err(); err != nil {
		r.log.Error("Ошибка при итерации по списку пользователей", slog.Any("error", err))
		return nil, fmt.Errorf("ошибка при итерации: %w", err)
	}

	return users, nil
}

// FindByID находит пользователя по его ID.
func (r *PostgresUserRepository) FindByID(ctx context.Context, id int64) (*models.User, error) {
	sql := `
        SELECT id, profile_id, email, password_hash, role, status, created_at, updated_at
        FROM users
        WHERE id = $1
    `
	var user models.User

	err := r.db.QueryRow(ctx, sql, id).Scan(
		&user.ID, &user.ProfileId, &user.Email,
		&user.PasswordHash, &user.Role, &user.Status, &user.CreatedAt, &user.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		r.log.Error(
			"Ошибка выполнения запроса на поиск пользователя по ID",
			slog.String("sql", sql),
			slog.Int64("id", id),
			slog.Any("error", err),
		)
		return nil, fmt.Errorf("не удалось выполнить запрос на поиск пользователя по id: %w", err)
	}

	return &user, nil
}

// FindProfileIDsByUserIDs принимает слайс ID пользователей и возвращает мапу [userID -> profileID].
func (r *PostgresUserRepository) FindProfileIDsByUserIDs(ctx context.Context, userIDs []int64) (map[int64]int64, error) {
	if len(userIDs) == 0 {
		return make(map[int64]int64), nil
	}

	query := "SELECT id, profile_id FROM users WHERE id = ANY($1)"

	r.log.Debug("Выполнение запроса на получение profile_id по user_id", slog.String("sql", query), slog.Any("user_ids", userIDs))

	rows, err := r.db.Query(ctx, query, userIDs)
	if err != nil {
		r.log.Error(
			"Ошибка выполнения запроса на получение profile_id",
			slog.String("sql", query),
			slog.Any("user_ids", userIDs),
			slog.Any("error", err),
		)
		return nil, fmt.Errorf("не удалось выполнить запрос: %w", err)
	}
	defer rows.Close()

	results := make(map[int64]int64)
	for rows.Next() {
		var userID, profileID int64
		if err := rows.Scan(&userID, &profileID); err != nil {
			r.log.Error("Ошибка сканирования строки при получении profile_id", slog.Any("error", err))
			return nil, fmt.Errorf("не удалось просканировать строку: %w", err)
		}
		results[userID] = profileID
	}

	if err = rows.Err(); err != nil {
		r.log.Error("Ошибка при итерации по результатам получения profile_id", slog.Any("error", err))
		return nil, fmt.Errorf("ошибка при итерации: %w", err)
	}

	return results, nil
}

// Update обновляет данные пользователя в базе данных.
func (r *PostgresUserRepository) Update(ctx context.Context, user *models.User) error {
	sql := `
		UPDATE users
		SET 
			role = $1, 
			status = $2, 
			password_hash = $3, 
			updated_at = $4
		WHERE id = $5
	`
	commandTag, err := r.db.Exec(ctx, sql,
		user.Role,
		user.Status,
		user.PasswordHash,
		user.UpdatedAt,
		user.ID,
	)

	if err != nil {
		r.log.Error(
			"Ошибка выполнения запроса на обновление пользователя",
			slog.String("sql", sql),
			slog.Int64("user_id", user.ID),
			slog.Any("error", err),
		)
		return fmt.Errorf("не удалось выполнить запрос на обновление пользователя: %w", err)
	}

	if commandTag.RowsAffected() == 0 {
		return ErrNotFound
	}
	r.log.Debug("Пользователь успешно обновлен", slog.Int64("user_id", user.ID))
	return nil
}
