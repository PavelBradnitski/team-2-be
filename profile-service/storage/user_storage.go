package storage

import (
	"database/sql"
	"fmt"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/models"
)

// UserStore - обрабатывает операции с пользователями в БД.
type UserStore struct {
	DB *sql.DB
}

// NewUserStore - конструктор для UserStore.
func NewUserStore(db *sql.DB) *UserStore {
	return &UserStore{DB: db}
}

// GetByID - ищет пользователя по ID (int64).
func (s *UserStore) GetByID(id int64) (*models.User, error) {
	user := &models.User{}
	var avatarURL sql.NullString

	query := "SELECT id, first_name, last_name, avatar_url FROM users WHERE id = $1"
	err := s.DB.QueryRow(query, id).Scan(&user.ID, &user.FirstName, &user.LastName, &avatarURL)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("пользователь с ID %d не найден", id)
		}
		return nil, err
	}

	if avatarURL.Valid {
		user.AvatarURL = &avatarURL.String
	}

	return user, nil
}

// Create - создает нового пользователя в БД.
func (s *UserStore) Create(req models.CreateProfileRequest) (*models.User, error) {
	user := &models.User{
		ID:        req.ID,
		FirstName: req.FirstName,
		LastName:  req.LastName,
	}

	query := "INSERT INTO users (id, first_name, last_name, avatar_url) VALUES ($1, $2, $3, NULL)"
	_, err := s.DB.Exec(query, user.ID, user.FirstName, user.LastName)
	if err != nil {
		return nil, err
	}

	return user, nil
}

// Update - обновляет имя и фамилию пользователя (id int64).
func (s *UserStore) Update(id int64, req models.UpdateProfileRequest) error {
	query := "UPDATE users SET first_name = $1, last_name = $2 WHERE id = $3"
	_, err := s.DB.Exec(query, req.FirstName, req.LastName, id)
	return err
}

// UpdateAvatar - обновляет URL аватара пользователя (id int64).
func (s *UserStore) UpdateAvatar(userID int64, avatarURL string) error {
	query := "UPDATE users SET avatar_url = $1 WHERE id = $2"
	_, err := s.DB.Exec(query, avatarURL, userID)
	return err
}

// DeleteAvatar - удаляет URL аватара пользователя (id int64).
func (s *UserStore) DeleteAvatar(userID int64) error {
	query := "UPDATE users SET avatar_url = NULL WHERE id = $1"
	_, err := s.DB.Exec(query, userID)
	return err
}
