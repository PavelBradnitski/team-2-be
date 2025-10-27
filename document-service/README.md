# Document Service

Это бэкенд-сервис, отвечающий за управление метаданными документов в системе. Он выступает в роли агрегатора, собирая информацию из других сервисов (Auth, User, Interaction, File Storage) для предоставления комплексного API для клиентских приложений.

## Основные возможности

*   **Полный CRUD** для документов (создание, чтение, обновление, удаление).
*   **Гибкий поиск**, сортировка и фильтрация списка документов.
*   **Аутентификация** на базе JWT-токенов.
*   **Авторизация** и проверка прав доступа (редактировать/удалять может только автор или администратор).
*   **Интеграция** с другими микросервисами для обогащения данных.
*   **Автоматические миграции** базы данных при старте приложения.
*   **Интерактивная документация API** с помощью Swagger.
*   **Полная контейнеризация** с помощью Docker и Docker Compose.
*   **Готовый CI/CD пайплайн** для GitLab.

## Структура проекта

Проект использует слоеную (layered) архитектуру для четкого разделения ответственности.

```
document-service/
├── cmd/
│   └── main.go         # Точка входа в приложение, инициализация зависимостей.
├── internal/
│   ├── clients/        # HTTP-клиенты для взаимодействия с другими микросервисами.
│   ├── config/         # Загрузка и валидация конфигурации из .env.
│   ├── dto/            # Data Transfer Objects - структуры для API запросов и ответов.
│   ├── handler/        # Обработчики HTTP-запросов (слой Gin). Содержит Auth Middleware.
│   ├── models/         # Модели данных, отражающие структуру таблиц в БД.
│   ├── repository/     # Логика взаимодействия с базой данных (SQL-запросы).
│   └── service/        # Слой бизнес-логики, оркестрация вызовов.
├── migrations/         # Файлы миграций базы данных (up/down).
├── Dockerfile          # Инструкции для сборки Docker-образа.
├── go.mod / go.sum     # Управление зависимостями Go.
└── README.md           # Этот файл.
```

## Установка и запуск

### 1. Переменные окружения

Создайте файл `.env` в корневой директории проекта (рядом с `docker-compose.yml`) по следующему шаблону:

```env
# .env.example

# Document Service Port
DOCUMENT_SERVICE_PORT=8081

# PostgreSQL Configuration
DB_HOST=postgres_db
DB_PORT=5432
DB_USER=it-camp-2025-team-2
DB_PASSWORD=Rq67Wg9hjbz8rSLb
DB_NAME=it_camp_2025_team_2_db


# JWT Secret Key (должен совпадать с auth-service)
JWT_SECRET=my_super_secret_key_that_is_long_and_secure

# URLs for other services (inside Docker network)
FILE_STORAGE_SERVICE_URL=http://file-storage-service:8082
INTERACTION_SERVICE_URL=http://interaction-service:8083
USER_SERVICE_URL=http://user-service:8080
```

### 2. Запуск с помощью Docker Compose

Это предпочтительный способ для разработки, так как он поднимает все необходимые сервисы.

```bash
# Находясь в директории с docker-compose.yml
make rebuild
```

Сервис будет доступен по адресу `http://localhost:8081`.

### 3. Локальный запуск (без Docker)

Для локального запуска убедитесь, что у вас установлены Go 1.21+ и запущена база данных PostgreSQL.

```bash
# Перейдите в директорию сервиса
cd document-service

# Установите зависимости
go mod tidy

# Запустите приложение
go run ./cmd/main.go
```

## Документация API (Swagger)

После запуска сервиса интерактивная документация API доступна по адресу:
[http://localhost:8081/swagger/index.html](http://localhost:8081/swagger/index.html)

---

## Примеры запросов к API

**Важно:** Все запросы требуют JWT-токена. В примерах ниже замените `<YOUR_JWT_TOKEN>` на ваш реальный токен.

### 1. Получение списка документов

`GET /api/documents`

**Базовый запрос:**
```bash
curl -X GET 'http://localhost:8081/api/documents' \
-H 'Authorization: Bearer <YOUR_JWT_TOKEN>'
```

**С поиском и сортировкой:**
```bash
curl -X GET 'http://localhost:8081/api/documents?search=отчет&sort_by=created_at&sort_order=asc' \
-H 'Authorization: Bearer <YOUR_JWT_TOKEN>'
```

### 2. Получение детальной информации о документе

`GET /api/documents/{id}`

```bash
curl -X GET 'http://localhost:8081/api/documents/1' \
-H 'Authorization: Bearer <YOUR_JWT_TOKEN>'
```

### 3. Создание нового документа

`POST /api/documents`

Запрос должен быть в формате `multipart/form-data`.

*   `file`: сам файл документа.
*   `data`: JSON-строка с метаданными.

```bash
curl -X POST 'http://localhost:8081/api/documents' \
-H 'Authorization: Bearer <YOUR_JWT_TOKEN>' \
-F 'file=@/path/to/your/document.pdf' \
-F 'data={"title":"Новый годовой отчет", "category":"Отчеты", "visible_to":["admin"]}'
```

### 4. Полное обновление документа

`PUT /api/documents/{id}`

```bash
curl -X PUT 'http://localhost:8081/api/documents/1' \
-H 'Authorization: Bearer <YOUR_JWT_TOKEN>' \
-H 'Content-Type: application/json' \
-d '{
    "title": "Обновленный годовой отчет 2025",
    "category": "Архивные отчеты",
    "visible_to": ["admin"]
}'
```

### 5. Частичное обновление документа

`PATCH /api/documents/{id}`

```bash
# Пример: изменяем только название
curl -X PATCH 'http://localhost:8081/api/documents/1' \
-H 'Authorization: Bearer <YOUR_JWT_TOKEN>' \
-H 'Content-Type: application/json' \
-d '{
    "title": "Финальная версия отчета 2025"
}'
```

### 6. Удаление документа

`DELETE /api/documents/{id}`

```bash
curl -X DELETE 'http://localhost:8081/api/documents/1' \
-H 'Authorization: Bearer <YOUR_JWT_TOKEN>'
```
*Ожидаемый успешный ответ: `204 No Content`.*