package contextkeys

type contextKey string

const (
	UserIDKey    contextKey = "userID"
	UserRoleKey  contextKey = "userRole"
	AuthTokenKey contextKey = "authToken"
	LoggerKey    contextKey = "logger"
)
