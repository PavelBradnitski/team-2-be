package config

// PostgresConfig хранит параметры для подключения к базе данных PostgreSQL.
type PostgresConfig struct {
	User     string
	Password string
	Host     string
	Port     string
	DBName   string
}

// SMTPConfig хранит параметры для подключения к SMTP-серверу (MailHog).
type SMTPConfig struct {
	Host   string
	Port   string
	Sender string // Email, от имени которого будут отправляться письма
}

// AppConfig хранит общие параметры приложения.
type AppConfig struct {
	JWTSecret   string // Секретный ключ для подписи JWT
	FrontendURL string // URL фронтенда для генерации ссылок в письмах
}

// MinioConfig хранит параметры для подключения к MinIO.
type MinioConfig struct {
	Endpoint        string // Внутренний адрес
	PublicEndpoint  string // Внешний адрес
	AccessKeyID     string
	SecretAccessKey string
	BucketName      string
	UseSSL          bool // false для локальной разработки
}
