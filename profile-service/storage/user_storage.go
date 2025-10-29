package storage

import (
	"database/sql"
	"fmt"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/profile-service/models"
)

// Обрабатывает операции с пользователями в БД
type UserStore struct {
	DB *sql.DB
}

// Новый UserStore
func NewUserStore(db *sql.DB) *UserStore {
	return &UserStore{DB: db}
}

// Поиск по ID
func (s *UserStore) GetByID(id string) (*models.User, error) {
	user := &models.User{}
	var avatarURL sql.NullString

	query := "SELECT id, first_name, last_name, avatar_url FROM profile WHERE id = $1"
	err := s.DB.QueryRow(query, id).Scan(&user.ID, &user.FirstName, &user.LastName, &avatarURL)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("пользователь с ID %s не найден", id)
		}
		return nil, err
	}

	if avatarURL.Valid {
		user.AvatarURL = &avatarURL.String
	}

	return user, nil
}

// Обновление имени и фамилии
func (s *UserStore) Update(id string, req models.UpdateProfileRequest) error {
	query := "UPDATE profile SET first_name = $1, last_name = $2 WHERE id = $3"
	_, err := s.DB.Exec(query, req.FirstName, req.LastName, id)
	return err
}

// Обновляет аватар
func (s *UserStore) UpdateAvatar(userID, avatarURL string) error {
	query := "UPDATE profile SET avatar_url = $1 WHERE id = $2"
	_, err := s.DB.Exec(query, avatarURL, userID)
	return err
}

// Удаляет фото профиля
func (s *UserStore) DeleteAvatar(userID string) error {
	query := "UPDATE profile SET avatar_url = NULL WHERE id = $1"
	_, err := s.DB.Exec(query, userID)
	return err
}

// Создаёт нового пользователя в БД с пустым аватаром
func (s *UserStore) Create(user *models.User) error {
	query := "INSERT INTO profile (id, first_name, last_name, avatar_url) VALUES ($1, $2, $3, NULL)"
	_, err := s.DB.Exec(query, user.ID, user.FirstName, user.LastName)
	return err
}
