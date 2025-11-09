package service

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-1-auth-definitions/roles"

	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/clients"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/contextkeys"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/models"
	"gitlab.ihub-2pmgames.by/it-camp-2025/team-2-be/user-service/internal/repository"

	"github.com/jackc/pgx/v5"
)

// --- МОКИ ДЛЯ ЗАВИСИМОСТЕЙ ---

type MockTx struct {
	mock.Mock
}

// Убедимся, что наш мок полностью реализует интерфейс pgx.Tx из v5
var _ pgx.Tx = (*MockTx)(nil)

func (m *MockTx) Commit(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}
func (m *MockTx) Rollback(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}
func (m *MockTx) Begin(ctx context.Context) (pgx.Tx, error) {
	args := m.Called(ctx)
	if tx := args.Get(0); tx != nil {
		return tx.(pgx.Tx), args.Error(1)
	}
	return nil, args.Error(1)
}
func (m *MockTx) CopyFrom(ctx context.Context, tableName pgx.Identifier, columnNames []string, rowSrc pgx.CopyFromSource) (int64, error) {
	args := m.Called(ctx, tableName, columnNames, rowSrc)
	return args.Get(0).(int64), args.Error(1)
}
func (m *MockTx) Exec(ctx context.Context, sql string, arguments ...interface{}) (pgconn.CommandTag, error) {
	args := m.Called(ctx, sql, arguments)
	if tag := args.Get(0); tag != nil {
		return tag.(pgconn.CommandTag), args.Error(1)
	}
	return pgconn.CommandTag{}, args.Error(1)
}
func (m *MockTx) Query(ctx context.Context, sql string, args ...interface{}) (pgx.Rows, error) {
	argsT := append([]interface{}{ctx, sql}, args...)
	calledArgs := m.Called(argsT...)
	if res := calledArgs.Get(0); res != nil {
		return res.(pgx.Rows), calledArgs.Error(1)
	}
	return nil, calledArgs.Error(1)
}
func (m *MockTx) QueryRow(ctx context.Context, sql string, args ...interface{}) pgx.Row {
	argsT := append([]interface{}{ctx, sql}, args...)
	calledArgs := m.Called(argsT...)
	if res := calledArgs.Get(0); res != nil {
		return res.(pgx.Row)
	}
	return nil
}
func (m *MockTx) SendBatch(ctx context.Context, b *pgx.Batch) pgx.BatchResults {
	args := m.Called(ctx, b)
	if res := args.Get(0); res != nil {
		return res.(pgx.BatchResults)
	}
	// ИСПРАВЛЕНО: возвращаем типизированный nil
	return (pgx.BatchResults)(nil)
}
func (m *MockTx) Conn() *pgx.Conn {
	args := m.Called()
	if res := args.Get(0); res != nil {
		return res.(*pgx.Conn)
	}
	return nil
}
func (m *MockTx) LargeObjects() pgx.LargeObjects {
	args := m.Called()
	if res := args.Get(0); res != nil {
		return res.(pgx.LargeObjects)
	}
	// ИСПРАВЛЕНО: возвращаем типизированный nil
	return pgx.LargeObjects{}
}

// ИСПРАВЛЕНО: Добавляем недостающий метод Prepare с правильной сигнатурой для v5
func (m *MockTx) Prepare(ctx context.Context, name, sql string) (*pgconn.StatementDescription, error) {
	args := m.Called(ctx, name, sql)
	if res := args.Get(0); res != nil {
		return res.(*pgconn.StatementDescription), args.Error(1)
	}
	return nil, args.Error(1)
}

// MockAuthService
type MockAuthService struct {
	mock.Mock
}

// Убедимся, что мок реализует интерфейс
var _ AuthServiceProvider = (*MockAuthService)(nil)

func (m *MockAuthService) GenerateSetPasswordToken(userID int64) (string, error) {
	args := m.Called(userID)
	return args.String(0), args.Error(1)
}
func (m *MockAuthService) SetPassword(ctx context.Context, token, password string) error {
	args := m.Called(ctx, token, password)
	return args.Error(0)
}
func (m *MockAuthService) Login(ctx context.Context, email, password string) (string, string, error) {
	args := m.Called(ctx, email, password)
	return args.String(0), args.String(1), args.Error(1)
}

func (m *MockAuthService) Logout(ctx context.Context, refreshToken string) error {
	args := m.Called(ctx, refreshToken)
	return args.Error(0)
}
func (m *MockAuthService) RefreshAccessToken(ctx context.Context, refreshToken string) (string, string, error) {
	args := m.Called(ctx, refreshToken)
	return args.String(0), args.String(1), args.Error(1)
}
func (m *MockAuthService) ValidateAccessToken(tokenString string) (*AuthClaims, error) {
	args := m.Called(tokenString)

	var claims *AuthClaims
	if ret := args.Get(0); ret != nil {
		claims = ret.(*AuthClaims)
	}

	return claims, args.Error(1)
}

// MockNotificationService
type MockNotificationService struct {
	mock.Mock
}

// Убедимся, что мок реализует интерфейс
var _ NotificationServiceProvider = (*MockNotificationService)(nil)

func (m *MockNotificationService) SendSetPasswordEmail(toEmail, token string) error {
	args := m.Called(toEmail, token)
	return args.Error(0)
}

// MockProfileServiceClient
type MockProfileServiceClient struct {
	mock.Mock
}

func (m *MockProfileServiceClient) CreateProfile(ctx context.Context, firstName, lastName string) (int64, error) {
	args := m.Called(ctx, firstName, lastName)
	return args.Get(0).(int64), args.Error(1)
}
func (m *MockProfileServiceClient) DeleteProfile(ctx context.Context, profileID string) error {
	args := m.Called(ctx, profileID)
	return args.Error(0)
}
func (m *MockProfileServiceClient) GetProfilesByIDs(ctx context.Context, ids []string) (map[int64]clients.ProfileInfo, error) {
	args := m.Called(ctx, ids)
	return args.Get(0).(map[int64]clients.ProfileInfo), args.Error(1)
}
func (m *MockProfileServiceClient) SearchProfiles(ctx context.Context, query string) ([]int64, error) {
	args := m.Called(ctx, query)

	var profileIDs []int64

	if ret := args.Get(0); ret != nil {
		profileIDs = ret.([]int64)
	}

	return profileIDs, args.Error(1)
}

// --- СТРУКТУРА ТЕСТОВОГО СЬЮТА ---

type UserServiceTestSuite struct {
	suite.Suite
	service     *UserService
	mockRepo    *MockUserRepository
	mockAuth    *MockAuthService
	mockNotify  *MockNotificationService
	mockProfile *MockProfileServiceClient
	mockTx      *MockTx
	testLogger  *slog.Logger
}

func (s *UserServiceTestSuite) SetupTest() {
	s.mockRepo = new(MockUserRepository)
	s.mockAuth = new(MockAuthService)
	s.mockNotify = new(MockNotificationService)
	s.mockProfile = new(MockProfileServiceClient)
	s.mockTx = new(MockTx)
	s.testLogger = slog.New(slog.NewTextHandler(io.Discard, nil))

	s.service = NewUserService(
		s.mockRepo,
		s.mockAuth,
		s.mockNotify,
		s.mockProfile,
		s.testLogger,
	)
}

func TestUserServiceTestSuite(t *testing.T) {
	suite.Run(t, new(UserServiceTestSuite))
}

// --- ТЕСТЫ ---
func (s *UserServiceTestSuite) TestCreateUser_Success() {
	// --- Arrange (Подготовка) ---
	ctx := context.WithValue(context.Background(), contextkeys.AuthTokenKey, "fake-token")
	args := CreateUserArgs{
		FirstName: "Иван",
		LastName:  "Иванов",
		Email:     "ivan@example.com",
		Role:      "specialist",
	}
	expectedProfileID := int64(123)
	expectedToken := "generated-jwt-token"

	// Настраиваем поведение моков
	s.mockRepo.On("FindByEmail", mock.Anything, args.Email).Return(nil, repository.ErrNotFound)
	s.mockProfile.On("CreateProfile", mock.Anything, args.FirstName, args.LastName).Return(expectedProfileID, nil)
	s.mockRepo.On("BeginTx", mock.Anything).Return(s.mockTx, nil)
	s.mockRepo.On("CreateInTx", mock.Anything, s.mockTx, mock.AnythingOfType("*models.User")).Return(nil)
	s.mockAuth.On("GenerateSetPasswordToken", int64(1)).Return(expectedToken, nil)
	s.mockTx.On("Commit", mock.Anything).Return(nil)
	s.mockTx.On("Rollback", mock.Anything).Return(nil)
	s.mockNotify.On("SendSetPasswordEmail", args.Email, expectedToken).Return(nil)

	// --- Act (Действие) ---
	user, err := s.service.CreateUser(ctx, args)

	// --- Assert (Проверка) ---
	s.NoError(err)
	s.NotNil(user)
	s.Equal(args.Email, user.Email)
	s.Equal(expectedProfileID, user.ProfileId)

	s.mockRepo.AssertExpectations(s.T())
	s.mockProfile.AssertExpectations(s.T())
	s.mockAuth.AssertExpectations(s.T())
	s.mockNotify.AssertExpectations(s.T())
	s.mockTx.AssertExpectations(s.T())
}

func (s *UserServiceTestSuite) TestCreateUser_EmailExists() {
	ctx := context.WithValue(context.Background(), contextkeys.AuthTokenKey, "fake-token")
	args := CreateUserArgs{
		FirstName: "Иван",
		LastName:  "Иванов",
		Email:     "ivan@example.com",
		Role:      "specialist",
	}

	// Настраиваем мок, чтобы он вернул существующего пользователя
	s.mockRepo.On("FindByEmail", mock.Anything, args.Email).Return(&models.User{}, nil)

	user, err := s.service.CreateUser(ctx, args)

	s.Nil(user)
	s.Error(err)
	s.True(errors.Is(err, ErrEmailExists))
	s.mockRepo.AssertExpectations(s.T())
	// Другие моки не должны были быть вызваны
	s.mockProfile.AssertNotCalled(s.T(), "CreateProfile", mock.Anything, mock.Anything, mock.Anything)
}

func (s *UserServiceTestSuite) TestCreateUser_ProfileCreationFails() {
	ctx := context.WithValue(context.Background(), contextkeys.AuthTokenKey, "fake-token")
	args := CreateUserArgs{
		FirstName: "Иван",
		LastName:  "Иванов",
		Email:     "ivan@example.com",
		Role:      "specialist",
	}

	s.mockRepo.On("FindByEmail", mock.Anything, args.Email).Return(nil, repository.ErrNotFound)
	// Имитируем ошибку от profile-service
	s.mockProfile.On("CreateProfile", mock.Anything, args.FirstName, args.LastName).Return(int64(0), errors.New("profile service unavailable"))

	user, err := s.service.CreateUser(ctx, args)

	s.Nil(user)
	s.Error(err)
	s.mockRepo.AssertExpectations(s.T())
	s.mockProfile.AssertExpectations(s.T())
}

func (s *UserServiceTestSuite) TestCreateUser_DBCreationFails_WithCompensation() {
	// Этот тест проверяет критически важную логику компенсации (удаление профиля)
	ctx := context.WithValue(context.Background(), contextkeys.AuthTokenKey, "fake-token")
	args := CreateUserArgs{
		FirstName: "Иван",
		LastName:  "Иванов",
		Email:     "ivan@example.com",
		Role:      "specialist",
	}
	profileID := int64(123)

	s.mockRepo.On("FindByEmail", mock.Anything, args.Email).Return(nil, repository.ErrNotFound)
	s.mockProfile.On("CreateProfile", mock.Anything, args.FirstName, args.LastName).Return(profileID, nil)
	s.mockRepo.On("BeginTx", mock.Anything).Return(s.mockTx, nil)
	// Имитируем ошибку при создании пользователя в БД
	s.mockRepo.On("CreateInTx", mock.Anything, s.mockTx, mock.AnythingOfType("*models.User")).Return(errors.New("db error"))
	s.mockProfile.On("DeleteProfile", mock.Anything, "123").Return(nil)
	s.mockTx.On("Rollback", mock.Anything).Return(nil)
	s.mockProfile.On("DeleteProfile", context.Background(), "123").Return(nil)
	// --- Act ---
	user, err := s.service.CreateUser(ctx, args)

	s.Nil(user)
	s.Error(err)
	s.mockRepo.AssertExpectations(s.T())
	s.mockProfile.AssertExpectations(s.T())
	s.mockAuth.AssertNotCalled(s.T(), "GenerateSetPasswordToken", mock.Anything)
}

func (s *UserServiceTestSuite) TestUpdateUserRole_Success() {
	userID := int64(1)
	newRole := "admin"

	// Настраиваем FindByID, чтобы он вернул пользователя
	s.mockRepo.On("FindByID", mock.Anything, userID).Return(&models.User{ID: userID, Role: "specialist"}, nil)
	// Настраиваем Update, чтобы он прошел успешно
	s.mockRepo.On("Update", mock.Anything, mock.MatchedBy(func(u *models.User) bool {
		return u.ID == userID && u.Role == roles.Role(newRole)
	})).Return(nil)

	user, err := s.service.UpdateUserRole(context.Background(), userID, newRole)

	s.NoError(err)
	s.NotNil(user)
	s.Equal(roles.Role(newRole), user.Role)
	s.mockRepo.AssertExpectations(s.T())
}

func (s *UserServiceTestSuite) TestUpdateUserRole_UserNotFound() {
	userID := int64(999)
	newRole := "admin"

	// Имитируем, что пользователь не найден
	s.mockRepo.On("FindByID", mock.Anything, userID).Return(nil, repository.ErrNotFound)

	user, err := s.service.UpdateUserRole(context.Background(), userID, newRole)

	s.Nil(user)
	s.Error(err)
	s.True(errors.Is(err, repository.ErrNotFound))
	s.mockRepo.AssertExpectations(s.T())
	// Update не должен был быть вызван
	s.mockRepo.AssertNotCalled(s.T(), "Update", mock.Anything, mock.Anything)
}
