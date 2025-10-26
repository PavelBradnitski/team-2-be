package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"regexp"
	"strings"
	"time"

	"gitlab.ihub-2pmgames.by/brodnitski.pavel/auth-definitions/roles"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/models"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/repository"
)

var (
	ErrEmailExists         = errors.New("пользователь с таким email уже существует")
	ErrInvalidEmail        = errors.New("невалидный email")
	ErrRequiredField       = errors.New("поле является обязательным")
	ErrRoleNotSupported    = errors.New("указанная роль не поддерживается")
	ErrFieldTooLong        = errors.New("поле не должно превышать 255 символов")
	ErrInvalidCharsInField = errors.New("недопустимые символы")
	ErrInvalidEmailFormat  = errors.New("невалидный Email")
)

var isAlphaRegex = regexp.MustCompile(`^[\p{L}]+$`)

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
	Role      string
}

// CreateUser - главный метод для создания пользователя (ADM-1.3, ADD-1.3.1).
func (s *UserService) CreateUser(ctx context.Context, args CreateUserArgs) (*models.User, error) {
	// Проверка валидности FirstName
	args.FirstName = strings.TrimSpace(args.FirstName)
	if args.FirstName == "" {
		return nil, fmt.Errorf(`%w: Поле "Имя" не должно быть пустым`, ErrRequiredField)
	}
	if len(args.FirstName) > 255 {
		return nil, fmt.Errorf(`%w: Имя`, ErrFieldTooLong)
	}
	if !isAlphaRegex.MatchString(args.FirstName) {
		return nil, fmt.Errorf(`%w в поле "Имя"`, ErrInvalidCharsInField)
	}

	// Проверка валидности LastName
	args.LastName = strings.TrimSpace(args.LastName)
	if args.LastName == "" {
		return nil, fmt.Errorf(`%w: Поле "Фамилия" не должно быть пустым`, ErrRequiredField)
	}
	if len(args.LastName) > 255 {
		return nil, fmt.Errorf(`%w: Фамилия`, ErrFieldTooLong)
	}
	if !isAlphaRegex.MatchString(args.LastName) {
		return nil, fmt.Errorf(`%w в поле "Фамилия"`, ErrInvalidCharsInField)
	}

	// Проверка валидности Email
	args.Email = strings.ToLower(strings.TrimSpace(args.Email))
	if args.Email == "" {
		return nil, fmt.Errorf("%w: Email", ErrRequiredField)
	}

	if !validateEmailFormat(args.Email) {
		return nil, ErrInvalidEmailFormat
	}

	if !(roles.IsValid(args.Role)) {
		return nil, ErrRoleNotSupported
	}

	_, err := s.repo.FindByEmail(ctx, args.Email)
	if err == nil {
		return nil, ErrEmailExists
	}
	if !errors.Is(err, repository.ErrNotFound) {
		return nil, fmt.Errorf("ошибка при проверке email: %w", err)
	}

	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		log.Printf("Ошибка начала транзакции: %v", err)
		return nil, errors.New("внутренняя ошибка сервера")
	}
	defer tx.Rollback(ctx)
	// TODO: добавить вызов profile-service с полями FirstName и LastName
	now := time.Now()
	user := &models.User{
		ProfileId: 1, // заменить на реальное значение из profile-service
		// FirstName: args.FirstName,
		// LastName:  args.LastName,
		Email:     args.Email,
		Role:      roles.Role(args.Role),
		Status:    models.StatusPendingConfirmation,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.repo.CreateInTx(ctx, tx, user); err != nil {
		log.Printf("Ошибка создания пользователя в транзакции: %v", err)
		return nil, errors.New("не удалось создать пользователя")
	}

	token, err := s.authService.GenerateSetPasswordToken(user.ID)
	if err != nil {
		// Это критическая ошибка. Логируем ее.
		log.Printf("КРИТИЧЕСКАЯ ОШИБКА: не удалось сгенерировать токен для пользователя %d: %v", user.ID, err)
		return nil, errors.New("внутренняя ошибка сервера")
	}

	if err := tx.Commit(ctx); err != nil {
		log.Printf("Ошибка коммита транзакции: %v", err)
		return nil, errors.New("внутренняя ошибка сервера")
	}
	// TODO: добавить механизм повтора или отправки воркеру
	// Отправляем email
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
	// TODO: добавить вызов profile-service для получения first+last name
	return users, nil
}

// UpdateUserRole обновляет роль для указанного пользователя.
func (s *UserService) UpdateUserRole(ctx context.Context, userID int64, newRole string) (*models.User, error) {
	if !roles.IsValid(newRole) {
		return nil, ErrRoleNotSupported
	}

	user, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, err
		}
		return nil, fmt.Errorf("не удалось найти пользователя для обновления: %w", err)
	}

	user.Role = roles.Role(newRole)
	user.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, user); err != nil {
		return nil, fmt.Errorf("не удалось обновить пользователя: %w", err)
	}

	return user, nil
}

// validateEmailFormat проверяет email
func validateEmailFormat(email string) bool {
	if len(email) > 250 {
		return false
	}

	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return false
	}
	localPart := parts[0]
	domainPart := parts[1]

	if localPart == "" || domainPart == "" {
		return false
	}

	if strings.Contains(email, " ") {
		return false
	}

	// --- Валидация Local part ---
	if strings.HasPrefix(localPart, ".") || strings.HasSuffix(localPart, ".") {
		return false
	}
	if strings.Contains(localPart, "..") {
		return false
	}

	for _, r := range localPart {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-' || r == '+') {
			return false
		}
	}

	// --- Валидация Domain part ---
	if !strings.Contains(domainPart, ".") {
		return false
	}
	if strings.HasPrefix(domainPart, "-") || strings.HasSuffix(domainPart, "-") {
		return false
	}

	for _, r := range domainPart {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '-') {
			return false
		}
	}

	return true
}
