package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-1-auth-definitions/roles"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/clients"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/contextkeys"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/models"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/repository"
)

// ListUsersResult - структура для возврата результата из сервиса.
type ListUsersResult struct {
	Users      []models.User
	NextCursor int64
	HasMore    bool
}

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

type UserServiceProvider interface {
	CreateUser(ctx context.Context, args CreateUserArgs) (*models.User, error)
	ListUsers(ctx context.Context, filter repository.UserFilter) (*ListUsersResult, error)
	GetUserByID(ctx context.Context, userID int64) (*models.User, error)
	UpdateUserRole(ctx context.Context, userID int64, newRole string) (*models.User, error)
	GetProfileIDsForUsers(ctx context.Context, userIDs []int64) (map[int64]int64, error)
}

// Убедимся, что наша конкретная реализация *UserService удовлетворяет этому интерфейсу.
var _ UserServiceProvider = (*UserService)(nil)

// UserService содержит бизнес-логику для управления пользователями.
type UserService struct {
	repo          repository.UserRepository
	authService   AuthServiceProvider
	notifyService NotificationServiceProvider
	profileClient clients.ProfileServiceClient
	log           *slog.Logger
}

// NewUserService создает новый экземпляр UserService.
func NewUserService(
	repo repository.UserRepository,
	authSvc AuthServiceProvider,
	notifySvc NotificationServiceProvider,
	profileClient clients.ProfileServiceClient,
	log *slog.Logger,
) *UserService {
	return &UserService{
		repo:          repo,
		authService:   authSvc,
		notifyService: notifySvc,
		profileClient: profileClient,
		log:           log,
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
		s.log.Error(
			"Ошибка при проверке email в базе данных",
			slog.String("email", args.Email),
			slog.Any("error", err),
		)
		return nil, fmt.Errorf("ошибка при проверке email: %w", err)
	}

	authToken, ok := ctx.Value(contextkeys.AuthTokenKey).(string)
	if !ok || authToken == "" {
		s.log.Error("Критическая ошибка: токен авторизации не найден в контексте")
		return nil, errors.New("отсутствует токен авторизации")
	}

	profileID, err := s.profileClient.CreateProfile(ctx, args.FirstName, args.LastName)
	if err != nil {
		s.log.Error("Не удалось создать профиль в profile-service", slog.Any("error", err))
		return nil, errors.New("внутренняя ошибка сервера: не удалось создать профиль")
	}
	s.log.Info("Профиль успешно создан в profile-service",
		slog.Int64("profile_id", profileID))
	profileIDStr := strconv.Itoa(int(profileID))
	defer func() {
		if err != nil {
			compensationCtx := context.WithValue(context.Background(), contextkeys.AuthTokenKey, authToken)
			s.log.Warn("Произошла ошибка, запускается компенсация: удаление профиля", slog.Int64("profile_id", profileID))
			if compensationErr := s.profileClient.DeleteProfile(compensationCtx, profileIDStr); compensationErr != nil {
				s.log.Error("КРИТИЧЕСКАЯ ОШИБКА: Компенсация не удалась. Профиль может остаться 'осиротевшим'",
					slog.Int64("profile_id", profileID),
					slog.Any("compensation_error", compensationErr),
				)
			}
		}
	}()

	var tx pgx.Tx
	tx, err = s.repo.BeginTx(ctx)
	if err != nil {
		s.log.Error("Ошибка начала транзакции", slog.Any("error", err))
		return nil, errors.New("внутренняя ошибка сервера")
	}
	defer tx.Rollback(ctx)

	now := time.Now()

	user := &models.User{
		ProfileId:    profileID,
		Email:        args.Email,
		Role:         roles.Role(args.Role),
		Status:       models.StatusPendingConfirmation,
		CreatedAt:    now,
		UpdatedAt:    now,
		PasswordHash: "",
	}

	if err = s.repo.CreateInTx(ctx, tx, user); err != nil {
		s.log.Error(
			"Ошибка создания пользователя в транзакции",
			slog.String("email", user.Email),
			slog.Any("error", err),
		)
		return nil, errors.New("не удалось создать пользователя")
	}

	token, err := s.authService.GenerateSetPasswordToken(user.ID)
	if err != nil {
		s.log.Error(
			"КРИТИЧЕСКАЯ ОШИБКА: не удалось сгенерировать токен",
			slog.Int64("user_id", user.ID),
			slog.Any("error", err),
		)
		return nil, errors.New("внутренняя ошибка сервера")
	}

	if err := tx.Commit(ctx); err != nil {
		s.log.Error(
			"Ошибка коммита транзакции при создании пользователя",
			slog.Int64("user_id", user.ID),
			slog.Any("error", err),
		)
		return nil, errors.New("внутренняя ошибка сервера")
	}

	s.log.Info("Пользователь успешно создан и сохранен в БД", slog.Int64("user_id", user.ID), slog.String("email", user.Email))
	// TODO: добавить механизм повтора или отправки воркеру
	// Отправляем email
	notifyErr := s.notifyService.SendSetPasswordEmail(user.Email, token)
	if notifyErr != nil {
		s.log.Warn(
			"Не удалось отправить письмо для установки пароля",
			slog.String("email", user.Email),
			slog.String("token", token),
			slog.Any("error", notifyErr),
		)
	}

	return user, nil
}

// ListUsers возвращает список пользователей на основе заданного фильтра.
func (s *UserService) ListUsers(ctx context.Context, filter repository.UserFilter) (*ListUsersResult, error) {
	if filter.Limit == 0 {
		filter.Limit = 20
	}
	s.log.Debug("Получение списка пользователей", slog.Any("filter", filter))

	repoFilter := filter

	if filter.Search != nil && *filter.Search != "" {
		s.log.Debug("Выполняется поиск в profile-service", slog.String("query", *filter.Search))

		// Предполагается, что у клиента есть метод SearchProfiles
		profileIDs, err := s.profileClient.SearchProfiles(ctx, *filter.Search)
		if err != nil {
			s.log.Warn(
				"Не удалось выполнить поиск в profile-service, поиск будет выполнен только по локальным данным",
				slog.Any("error", err),
			)
			// Не прерываем выполнение, а просто продолжаем без profileIDs
		} else {
			s.log.Debug("Из profile-service получены ID", slog.Any("profile_ids", profileIDs))
			repoFilter.ProfileIDs = profileIDs
		}
	}

	users, err := s.repo.List(ctx, repoFilter)
	if err != nil {
		s.log.Error(
			"Не удалось получить список пользователей из репозитория",
			slog.Any("filter", repoFilter),
			slog.Any("error", err),
		)
		return nil, errors.New("внутренняя ошибка сервера")
	}

	hasMore := false
	if len(users) > filter.Limit {
		hasMore = true
		users = users[:filter.Limit]
	}

	if len(users) == 0 {
		return &ListUsersResult{
			Users:      []models.User{},
			NextCursor: 0,
			HasMore:    false,
		}, nil
	}

	profileIDs := make([]string, 0, len(users))
	for _, u := range users {
		if u.ProfileId != 0 {
			profileIDStr := strconv.FormatInt(u.ProfileId, 10)
			profileIDs = append(profileIDs, profileIDStr)
		}
	}

	authToken, ok := ctx.Value(contextkeys.AuthTokenKey).(string)
	if !ok || authToken == "" {
		s.log.Error("Критическая ошибка: токен авторизации не найден в контексте")
		return nil, errors.New("отсутствует токен авторизации")
	}

	profilesMap, err := s.profileClient.GetProfilesByIDs(ctx, profileIDs)
	if err != nil {
		s.log.Error("Не удалось получить данные из profile-service", slog.Any("error", err))
		// В этом случае мы можем решить вернуть пользователей без имен, а не падать с ошибкой.
		// Это делает наш сервис более устойчивым к недоступности profile-service.
		// Просто логируем ошибку и возвращаем то, что есть.
		return &ListUsersResult{
			Users:      users,
			NextCursor: 0,
			HasMore:    false,
		}, nil // Возвращаем неполные данные
	}

	enrichedUsers := make([]models.User, len(users))
	for i, u := range users {
		enrichedUser := u // Копируем пользователя
		if profile, ok := profilesMap[u.ProfileId]; ok {
			enrichedUser.FirstName = profile.FirstName
			enrichedUser.LastName = profile.LastName
		}
		enrichedUsers[i] = enrichedUser
	}

	var nextCursor int64 = 0
	if hasMore {
		// Курсором для следующего запроса будет ID последнего элемента.
		nextCursor = enrichedUsers[len(enrichedUsers)-1].ID
	}

	result := &ListUsersResult{
		Users:      enrichedUsers, // Здесь уже обогащенные пользователи
		NextCursor: nextCursor,
		HasMore:    hasMore,
	}
	return result, nil
}

// GetUserByID находит одного пользователя по ID и обогащает его данными из profile-service.
func (s *UserService) GetUserByID(ctx context.Context, userID int64) (*models.User, error) {
	user, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if user.ProfileId == 0 {
		s.log.Warn("У пользователя отсутствует ProfileId", slog.Int64("user_id", userID))
		return user, nil
	}
	profileIDStr := strconv.FormatInt(user.ProfileId, 10)

	profilesMap, err := s.profileClient.GetProfilesByIDs(ctx, []string{profileIDStr})
	if err != nil {
		s.log.Error(
			"Не удалось получить данные из profile-service для одного пользователя",
			slog.Int64("user_id", userID),
			slog.Int64("profile_id", user.ProfileId),
			slog.Any("error", err),
		)
		// Важное решение: мы не падаем с ошибкой, а возвращаем частичные данные.
		// Это делает наш сервис более устойчивым.
		return user, nil
	}

	if profile, ok := profilesMap[user.ProfileId]; ok {
		user.FirstName = profile.FirstName
		user.LastName = profile.LastName
		user.AvatarURL = profile.AvatarURL
	} else {
		s.log.Warn("profile-service не вернул данные для профиля", slog.Int64("profile_id", user.ProfileId))
	}

	return user, nil
}

// GetProfileIDsForUsers является thin-wrapper'ом вокруг метода репозитория
// для получения мапы [userID -> profileID].
func (s *UserService) GetProfileIDsForUsers(ctx context.Context, userIDs []int64) (map[int64]int64, error) {
	s.log.Debug("Запрос на получение profile_id для списка пользователей", slog.Any("user_ids", userIDs))

	profileIDsMap, err := s.repo.FindProfileIDsByUserIDs(ctx, userIDs)
	if err != nil {
		return nil, errors.New("внутренняя ошибка сервера")
	}

	return profileIDsMap, nil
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
		s.log.Error(
			"Ошибка поиска пользователя для обновления роли",
			slog.Int64("user_id", userID),
			slog.Any("error", err),
		)
		return nil, errors.New("внутренняя ошибка сервера")
	}
	oldRole := user.Role
	user.Role = roles.Role(newRole)
	user.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, user); err != nil {
		s.log.Error(
			"Ошибка обновления роли пользователя в репозитории",
			slog.Int64("user_id", userID),
			slog.String("new_role", newRole),
			slog.Any("error", err),
		)
		return nil, errors.New("внутренняя ошибка сервера")
	}
	s.log.Info(
		"Роль пользователя успешно обновлена",
		slog.Int64("user_id", userID),
		slog.String("old_role", string(oldRole)),
		slog.String("new_role", newRole),
	)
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
