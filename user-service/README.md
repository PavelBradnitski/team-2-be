# User Service API

Этот сервис является бэкендом для управления пользователями, включая их создание, аутентификацию и авторизацию на основе ролей. Он написан на Go (Golang) и следует принципам слоеной архитектуры.

## ✨ Основные возможности

*   **Управление пользователями:** Создание и получение списка пользователей с поиском и пагинацией.
*   **Аутентификация:** Вход в систему на основе JWT (JSON Web Tokens).
*   **Регистрация:** Установка пароля по безопасной ссылке, отправленной на email.
*   **Авторизация:** Защита эндпоинтов на основе ролей (например, только `Администратор` может создавать пользователей).
*   **Документация API:** Автоматически генерируемая интерактивная документация с помощью Swagger.
*   **Миграции БД:** Версионирование схемы базы данных с помощью `golang-migrate`.
*   **Контейнеризация:** Полная поддержка Docker и Docker Compose для легкого запуска всего стека.
*   **CORS:** Настроен для интеграции с веб-приложениями.

## 📂 Структура проекта

```text
.
├── user-service/           # Исходный код сервиса
|   ├── cmd/
|   │   └── main.go         # Точка входа в приложение, инициализация и запуск
|   ├── docs/               # Автоматически сгенерированные файлы Swagger
|   ├── internal/
|   │   ├── handler/        # HTTP-обработчики (слой представления), DTO, Middleware
|   │   ├── models/         # Внутренние модели данных (доменные сущности)
|   │   ├── repository/     # Слой работы с базой данных (PostgreSQL)
|   │   └── service/        # Слой бизнес-логики (User, Auth, Notification сервисы)
|   ├── migrations/             # SQL-файлы для миграций базы данных
|   └── pkg/
|       ├── config/         # Структуры для конфигурации
|       └── postgres/       # Логика подключения к PostgreSQL
├── docker-compose.yml      # Описание запуска всех сервисов (app, db, mailhog)
├── Dockerfile              # Инструкция по сборке Docker-образа приложения
├── env-example             # Пример файла с переменными окружения
├── go.mod                  # Определение модуля Go и зависимостей
├── go.sum                  # Контрольные суммы зависимостей

├── README.md               # Документация проекта        
```

## 🚀 Начало работы

### Предварительные требования

1.  **Docker** и **Docker Compose**
2.  **Go** (`v1.24`+)
3.  **migrate-cli** (опционально, для создания новых миграций)

### Установка и запуск

1.  **Клонируйте репозиторий:**
    ```bash
    git clone <адрес_вашего_репозитория>
    cd <имя_папки_проекта>
    ```

2.  **Настройте окружение:**
    ```bash
    cp env-example .env
    ```
    Заполните `.env` необходимыми значениями.

3.  **Запустите проект:**
```bash
# Находясь в директории с docker-compose.yml
make rebuild
```

Сервис будет доступен по адресу: `http://localhost:8080`.

## 📚 API Документация

Интерактивная документация Swagger UI доступна по адресу:
`http://localhost:8080/swagger/index.html`

Для обновления документации выполните:
```bash
swag init -g ./user-service/cmd/main.go -o ./user-service/docs
```

## ⚡ Примеры запросов (curl)

### Аутентификация

**1. Вход в систему (Login)**
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@example.com",
    "password": "MyStrongPassword123"
  }'
```

**2. Установка пароля по токену из письма(генерируется запросом 4)**
```bash
curl -X POST http://localhost:8080/api/v1/auth/set-password \
  -H "Content-Type: application/json" \
  -d '{
    "token": "JWT_TOKEN_FROM_EMAIL",
    "password": "NewStrongPassword123!"
  }'
```

### Пользователи

> ⚠️ Для этих запросов требуется заголовок `Authorization: Bearer <TOKEN>`, полученный при логине.

**3. Получить список пользователей (доступно всем авторизованным)**
```bash
# Базовый запрос
curl -X GET http://localhost:8080/api/v1/users \
  -H "Authorization: Bearer <YOUR_ACCESS_TOKEN>"

# С поиском и пагинацией
curl -X GET "http://localhost:8080/api/v1/users?search=Admin&limit=5&offset=0" \
  -H "Authorization: Bearer <YOUR_ACCESS_TOKEN>"
```

**4. Создать пользователя (только Администратор)**
```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Authorization: Bearer <ADMIN_ACCESS_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{
    "first_name": "Иван",
    "last_name": "Иванов",
    "email": "ivan.ivanov@example.com",
    "role": "specialist"
  }'
```

**5. Изменить роль пользователя(указывается после .../users/) (только Администратор)**
```bash
curl -X PUT http://localhost:8080/api/v1/users/2/role \
  -H "Authorization: Bearer <ADMIN_ACCESS_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{
    "role": "manager"
  }'
```
