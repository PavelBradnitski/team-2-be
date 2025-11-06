Отлично! Теперь у меня есть пример README. Создам аналогичный для Category Service:

# Category Service

Это бэкенд-сервис, отвечающий за управление категориями документов в системе. Сервис предоставляет REST API для создания, получения и управления категориями с системой авторизации на основе ролей.

## Основные возможности

*   **CRUD операции** для категорий (создание, чтение, список).
*   **Авторизация на основе ролей** - создание категорий доступно только администраторам и HR.
*   **Гибкий поиск** - получение всех категорий или конкретных по списку ID.
*   **Аутентификация** на базе JWT-токенов.
*   **Автоматические миграции** базы данных при старте приложения.
*   **Интерактивная документация API** с помощью Swagger.
*   **Полная контейнеризация** с помощью Docker и Docker Compose.
*   **Dependency Injection** с использованием Fx для управления зависимостями.

## Структура проекта

Проект использует слоеную (layered) архитектуру для четкого разделения ответственности.

```
category-service/
├── cmd/
│   └── main.go              # Точка входа в приложение, инициализация зависимостей с Fx.
├── internal/
│   ├── dto/                 # Data Transfer Objects - структуры для API запросов и ответов.
│   ├── handler/             # Обработчики HTTP-запросов (слой Gin). Содержит Auth Middleware.
│   ├── models/              # Модели данных, отражающие структуру таблиц в БД.
│   ├── repository/          # Логика взаимодействия с базой данных (SQL-запросы).
│   └── service/             # Слой бизнес-логики, проверка прав доступа.
├── migrations/              # Файлы миграций базы данных.
├── pkg/
│   ├── config/              # Загрузка и валидация конфигурации из .env.
│   ├── logger/              # Настройка логгера для разных окружений.
│   ├── migrations/          # Логика применения миграций базы данных.
│   └── postgres/            # Инициализация подключения к PostgreSQL.
├── Dockerfile               # Инструкции для сборки Docker-образа.
├── go.mod / go.sum          # Управление зависимостями Go.
└── README.md                # Этот файл.
```

## Установка и запуск

### 1. Переменные окружения

Сервис использует общий `.env` файл в корне проекта. Убедитесь, что в нем присутствуют следующие переменные:

```env
# Category Service Port
CATEGORY_SERVICE_PORT=8085

# Environment Mode
ENV_MODE=dev

# PostgreSQL Configuration
DB_HOST=postgres_db
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password
DB_NAME=team2db

# JWT Secret Key (должен совпадать с auth-service)
JWT_SECRET=my_super_secret_key_that_is_long_and_secure
```

### 2. Запуск с помощью Docker Compose

Это предпочтительный способ для разработки, так как он поднимает все необходимые сервисы.

```bash
# Находясь в корневой директории проекта
make up

# Или для пересборки и запуска только category-service
make up service=category-service
```

Сервис будет доступен по адресу `http://localhost:8085`.

### 3. Локальный запуск (без Docker)

Для локального запуска убедитесь, что у вас установлены Go 1.24+ и запущена база данных PostgreSQL.

```bash
# Перейдите в директорию сервиса
cd category-service

# Установите зависимости
go mod tidy

# Запустите приложение
go run ./cmd/main.go
```

## Документация API (Swagger)

После запуска сервиса интерактивная документация API доступна по адресу:
[http://localhost:8085/swagger/index.html](http://localhost:8085/swagger/index.html)

---

## Примеры запросов к API

**Важно:** Все запросы требуют JWT-токена. В примерах ниже замените `<YOUR_JWT_TOKEN>` на ваш реальный токен.

### 1. Создание новой категории

`POST /api/v1/categories`

**Доступно только для ролей:** `Admin`, `HR`

```bash
curl -X POST 'http://localhost:8085/api/v1/categories' \
-H 'Authorization: Bearer <YOUR_JWT_TOKEN>' \
-H 'Content-Type: application/json' \
-d '{
    "name": "Отчеты"
}'
```

**Успешный ответ:**
```json
{
    "id": 1
}
```

### 2. Получение списка всех категорий

`GET /api/v1/categories`

```bash
curl -X GET 'http://localhost:8085/api/v1/categories' \
-H 'Authorization: Bearer <YOUR_JWT_TOKEN>'
```

**Успешный ответ:**
```json
[
    {
        "id": 1,
        "name": "Отчеты"
    },
    {
        "id": 2,
        "name": "Презентации"
    }
]
```

### 3. Получение категорий по списку ID

`GET /api/v1/categories?ids=1,2,3`

```bash
curl -X GET 'http://localhost:8085/api/v1/categories?ids=1,2,3' \
-H 'Authorization: Bearer <YOUR_JWT_TOKEN>'
```

### 4. Получение категории по ID

`GET /api/v1/categories/{id}`

```bash
curl -X GET 'http://localhost:8085/api/v1/categories/1' \
-H 'Authorization: Bearer <YOUR_JWT_TOKEN>'
```

**Успешный ответ:**
```json
{
    "id": 1,
    "name": "Отчеты"
}
```

## Модель данных

### Таблица categories

```sql
CREATE TABLE categories (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255) UNIQUE NOT NULL
);
```

### Модель Category

```go
type Category struct {
    ID   int64  `json:"id" example:"1"`
    Name string `json:"name" example:"Отчеты"`
}
```

## Коды ответов

- `200` - Успешный запрос
- `201` - Категория успешно создана
- `400` - Неверный формат запроса
- `401` - Требуется аутентификация
- `403` - Доступ запрещен (недостаточно прав)
- `404` - Категория не найдена
- `409` - Категория с таким именем уже существует
- `500` - Внутренняя ошибка сервера

## Разработка

### Добавление новых миграций

1. Создайте файлы миграций в папке `migrations/` с именами в формате:
   - `000002_migration_name.up.sql`
   - `000002_migration_name.down.sql`

2. Миграции применяются автоматически при запуске приложения.

### Локальная разработка

```bash
# Запуск с горячей перезагрузкой (air)
air

# Генерация Swagger документации
swag init -g cmd/main.go

# Запуск тестов
go test ./...
```

---

**Category Service** является частью микросервисной архитектуры Team 2 Backend и обеспечивает централизованное управление категориями документов во всей системе.