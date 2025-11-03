package contextkeys

// Тип key используется для создания уникальных ключей контекста, чтобы избежать коллизий.
type key string

const (
	// UserIDKey - ключ для хранения ID пользователя в контексте.
	UserIDKey key = "user_id"
	// UserRoleKey - ключ для хранения роли пользователя в контексте.
	UserRoleKey key = "user_role"
)
