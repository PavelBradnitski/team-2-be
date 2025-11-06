# Profile Service

Это бэкенд-сервис, отвечающий за управление пользовательскими профилями в системе. Сервис предоставляет REST API для создания, получения, обновления профилей и управления аватарами пользователей с интеграцией MinIO для хранения файлов.

## Основные возможности

*   **Полный CRUD** для профилей пользователей (создание, чтение, обновление).
*   **Управление аватарами** - загрузка, удаление и хранение фотографий профилей в MinIO.
*   **Массовое получение** профилей по списку ID.
*   **Аутентификация** на базе JWT-токенов.
*   **Авторизация** - пользователи могут работать только со своими профилями.
*   **Интеграция с MinIO** для хранения и раздачи файлов.
*   **Автоматические миграции** базы данных при старте приложения.
*   **Автоматическая настройка MinIO** bucket при запуске сервиса.
*   **Интерактивная документация API** с помощью Swagger.
*   **Полная контейнеризация** с помощью Docker и Docker Compose.
*   **Dependency Injection** с использованием Fx для управления зависимостями.

## Структура проекта

Проект использует слоеную (layered) архитектуру для четкого разделения ответственности.

```
profile-service/
├── cmd/
│   └── main.go              # Точка входа в приложение, инициализация зависимостей с Fx.
├── internal/
│   ├── dto/                 # Data Transfer Objects - структуры для API запросов и ответов.
│   ├── handler/             # Обработчики HTTP-запросов (слой Gin). Содержит Auth Middleware.
│   ├── models/              # Модели данных, отражающие структуру таблиц в БД.
│   ├── repository/          # Логика взаимодействия с базой данных (SQL-запросы).
│   └── service/             # Слой бизнес-логики, интеграция с MinIO.
├── migrations/              # Файлы миграций базы данных.
├── pkg/
│   ├── config/              # Загрузка и валидация конфигурации из .env.
│   ├── logger/              # Настройка логгера для разных окружений.
│   ├── migrations/          # Логика применения миграций базы данных.
│   ├── minio/               # Клиент для работы с MinIO.
│   └── postgres/            # Инициализация подключения к PostgreSQL.
├── Dockerfile               # Инструкции для сборки Docker-образа.
├── docker-compose.yml       # Конфигурация для запуска всех сервисов.
├── go.mod / go.sum          # Управление зависимостями Go.
└── README.md                # Этот файл.
```

## Установка и запуск

### 1. Переменные окружения

Сервис использует общий `.env` файл в корне проекта. Убедитесь, что в нем присутствуют следующие переменные:

```env
# Profile Service Port
PROFILE_SERVICE_PORT=8084

# Environment Mode
ENV_MODE=dev

# PostgreSQL Configuration
DB_HOST=postgres_db
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password
DB_NAME=team2db

# JWT Secret Key (должен совпадать с auth-service)
JWT_SECRET_KEY=my_super_secret_key_that_is_long_and_secure

# MinIO Configuration
MINIO_ENDPOINT=minio:9000
MINIO_PUBLIC_ENDPOINT=localhost:9000
MINIO_ACCESS_KEY_ID=minioadmin
MINIO_SECRET_ACCESS_KEY=minioadmin
MINIO_USE_SSL=false
PROFILE_MINIO_BUCKET_NAME=profiles
```

### 2. Запуск с помощью Docker Compose

Это предпочтительный способ для разработки, так как он поднимает все необходимые сервисы.

```bash
# Находясь в корневой директории проекта
make up

# Или для пересборки и запуска только profile-service
make up service=profile-service
```

Сервис будет доступен по адресу `http://localhost:8084`.

### 3. Локальный запуск (без Docker)

Для локального запуска убедитесь, что у вас установлены Go 1.24+ и запущены PostgreSQL и MinIO.

```bash
# Перейдите в директорию сервиса
cd profile-service

# Установите зависимости
go mod tidy

# Запустите приложение
go run ./cmd/main.go
```

## Документация API (Swagger)

После запуска сервиса интерактивная документация API доступна по адресу:
[http://localhost:8084/swagger/index.html](http://localhost:8084/swagger/index.html)

---

## Примеры запросов к API

**Важно:** Все запросы требуют JWT-токена. В примерах ниже замените `<YOUR_JWT_TOKEN>` на ваш реальный токен.

### 1. Создание профиля

`POST /api/v1/profile`

**Доступно только для администраторов**

```bash
curl -X POST 'http://localhost:8084/api/v1/profile' \
-H 'Authorization: Bearer <YOUR_JWT_TOKEN>' \
-H 'Content-Type: application/json' \
-d '{
    "firstName": "Иван",
    "lastName": "Иванов"
}'
```

**Успешный ответ:**
```json
{
    "id": 1
}
```

### 2. Получение профиля пользователя

`GET /api/v1/profile/{userId}`

```bash
curl -X GET 'http://localhost:8084/api/v1/profile/1' \
-H 'Authorization: Bearer <YOUR_JWT_TOKEN>'
```

**Успешный ответ:**
```json
{
    "firstName": "Иван",
    "lastName": "Иванов",
    "avatar_url": "https://cdn.example.com/profiles/1-abc123-avatar.png"
}
```

### 3. Обновление профиля

`PUT /api/v1/profile/{userId}`

```bash
curl -X PUT 'http://localhost:8084/api/v1/profile/1' \
-H 'Authorization: Bearer <YOUR_JWT_TOKEN>' \
-H 'Content-Type: application/json' \
-d '{
    "firstName": "Петр",
    "lastName": "Петров"
}'
```

### 4. Загрузка аватара

`POST /api/v1/profile/{userId}/photo`

```bash
curl -X POST 'http://localhost:8084/api/v1/profile/1/photo' \
-H 'Authorization: Bearer <YOUR_JWT_TOKEN>' \
-F 'photo=@/path/to/avatar.jpg'
```

**Успешный ответ:**
```json
{
    "avatar_url": "https://cdn.example.com/profiles/1-abc123-avatar.jpg"
}
```

### 5. Удаление аватара

`DELETE /api/v1/profile/{userId}/photo`

```bash
curl -X DELETE 'http://localhost:8084/api/v1/profile/1/photo' \
-H 'Authorization: Bearer <YOUR_JWT_TOKEN>'
```

*Ожидаемый успешный ответ: `204 No Content`.*

### 6. Массовое получение профилей

`POST /api/v1/profiles/batch-get`

```bash
curl -X POST 'http://localhost:8084/api/v1/profiles/batch-get' \
-H 'Authorization: Bearer <YOUR_JWT_TOKEN>' \
-H 'Content-Type: application/json' \
-d '{
    "userIds": ["1", "2", "3"]
}'
```

**Успешный ответ:**
```json
{
    "profiles": {
        "1": {
            "firstName": "Иван",
            "lastName": "Иванов",
            "avatar_url": "https://cdn.example.com/profiles/1-abc123-avatar.png"
        },
        "2": {
            "firstName": "Петр",
            "lastName": "Петров",
            "avatar_url": null
        }
    }
}
```

## Модель данных

### Таблица profiles

```sql
CREATE TABLE profiles (
    id BIGSERIAL PRIMARY KEY,
    first_name VARCHAR(255) NOT NULL,
    last_name VARCHAR(255) NOT NULL,
    avatar_url VARCHAR(1024),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);
```

### Модель Profile

```go
type Profile struct {
    ID        int64     `db:"id"`
    FirstName string    `db:"first_name"`
    LastName  string    `db:"last_name"`
    AvatarURL *string   `db:"avatar_url"`
    CreatedAt time.Time `db:"created_at"`
    UpdatedAt time.Time `db:"updated_at"`
}
```

## Коды ответов

- `200` - Успешный запрос
- `201` - Профиль успешно создан
- `204` - Аватар успешно удален
- `400` - Неверный формат запроса
- `401` - Требуется аутентификация
- `403` - Доступ запрещен (недостаточно прав)
- `404` - Профиль не найден
- `500` - Внутренняя ошибка сервера

## Интеграция с MinIO

Сервис автоматически настраивает MinIO bucket при запуске:
- Создает bucket если не существует
- Устанавливает политику доступа для публичного чтения
- Генерирует уникальные имена файлов с UUID
- Поддерживает как внутренние, так и публичные endpoint'ы

## Разработка

### Добавление новых миграций

1. Создайте файлы миграций в папке `migrations/` с именами в формате:
   - `000002_migration_name.up.sql`
   - `000002_migration_name.down.sql`

2. Миграции применяются автоматически при запуске приложения.

### Запуск тестов

```bash
# Перейдите в директорию сервиса
cd profile-service

# Запустите тесты
go test ./...
```

### Локальная разработка

```bash
# Запуск с горячей перезагрузкой (air)
air

# Генерация Swagger документации
swag init -g cmd/main.go

# Запуск линтера
golangci-lint run
```

---

**Profile Service** является частью микросервисной архитектуры Team 2 Backend и обеспечивает централизованное управление пользовательскими профилями и аватарами во всей системе.