package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/models"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/repository"
)

var (
	ErrEmailExists      = errors.New("пользователь с таким email уже существует")
	ErrInvalidEmail     = errors.New("невалидный email")
	ErrRequiredField    = errors.New("поле является обязательным")
	ErrRoleNotSupported = errors.New("указанная роль не поддерживается")
)

// UserService содержит бизнес-логику для управления пользователями.
type UserService struct {
	repo          repository.UserRepository
	authService   *AuthService
	notifyService *NotificationService
}

// NewUserService создает новый экземпляр UserService.
func NewUserService(repo repository.UserRepository, authSvc *AuthService, notifySvc *NotificationService) *UserService {
	return &UserService{
		repo:          repo,
		authService:   authSvc,
		notifyService: notifySvc,
	}
}

// CreateUserArgs - структура для аргументов функции создания пользователя.
type CreateUserArgs struct {
	FirstName string
	LastName  string
	Email     string
	Role      models.UserRole
}

// CreateUser - главный метод для создания пользователя (ADM-1.3, ADD-1.3.1).
func (s *UserService) CreateUser(ctx context.Context, args CreateUserArgs) (*models.User, error) {
	args.Email = strings.ToLower(strings.TrimSpace(args.Email))
	if args.FirstName == "" {
		return nil, fmt.Errorf("%w: Имя", ErrRequiredField)
	}
	if args.LastName == "" {
		return nil, fmt.Errorf("%w: Фамилия", ErrRequiredField)
	}
	if args.Email == "" {
		return nil, fmt.Errorf("%w: Email", ErrRequiredField)
	}

	switch args.Role {
	case models.RoleAdmin, models.RoleHR, models.RoleManager, models.RoleSpecialist:
	default:
		return nil, ErrRoleNotSupported
	}

	_, err := s.repo.FindByEmail(ctx, args.Email)
	if err == nil {
		return nil, ErrEmailExists
	}
	if !errors.Is(err, repository.ErrNotFound) {
		return nil, fmt.Errorf("ошибка при проверке email: %w", err)
	}

	now := time.Now()
	user := &models.User{
		FirstName: args.FirstName,
		LastName:  args.LastName,
		Email:     args.Email,
		Role:      args.Role,
		Status:    models.StatusPendingConfirmation,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.repo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("не удалось создать пользователя: %w", err)
	}

	token, err := s.authService.GenerateSetPasswordToken(user.ID)
	if err != nil {
		// Это критическая ошибка, но пользователь уже создан.
		// В идеале нужна транзакция, но пока просто логируем.
		log.Printf("КРИТИЧЕСКАЯ ОШИБКА: не удалось сгенерировать токен для пользователя %d: %v", user.ID, err)
		return user, nil // Возвращаем пользователя, но без отправки письма
	}

	// 6. Отправляем email
	err = s.notifyService.SendSetPasswordEmail(user.Email, token)
	if err != nil {
		// Не считаем это фатальной ошибкой для API-ответа.
		log.Printf("ОШИБКА: не удалось отправить письмо для установки пароля пользователю %s: %v", user.Email, err)
	}

	return user, nil
}

// ListUsers возвращает список пользователей на основе заданного фильтра.
func (s *UserService) ListUsers(ctx context.Context, filter repository.UserFilter) ([]models.User, error) {
	if filter.Limit == 0 {
		filter.Limit = 20
	}

	users, err := s.repo.List(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("не удалось получить список пользователей: %w", err)
	}

	return users, nil
}

// UpdateUserRole обновляет роль для указанного пользователя.
func (s *UserService) UpdateUserRole(ctx context.Context, userID int64, newRole models.UserRole) (*models.User, error) {
	switch newRole {
	case models.RoleAdmin, models.RoleHR, models.RoleManager, models.RoleSpecialist:
		// Роль корректна
	default:
		return nil, ErrRoleNotSupported
	}

	user, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, err
		}
		return nil, fmt.Errorf("не удалось найти пользователя для обновления: %w", err)
	}

	user.Role = newRole
	user.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, user); err != nil {
		return nil, fmt.Errorf("не удалось обновить пользователя: %w", err)
	}

	return user, nil
}
