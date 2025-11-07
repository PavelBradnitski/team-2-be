# Team 2 Backend - Корпоративный портал документов

## О проекте

Корпоративный портал - это микросервисная система управления документами с системой ролей, аутентификацией и социальными взаимодействиями. Система позволяет сотрудникам компании загружать, просматривать и взаимодействовать с корпоративными документами.

### Основные возможности
- Управление документами - загрузка, просмотр, поиск и фильтрация PDF-документов
- Система ролей - дифференцированный доступ для разных категорий сотрудников
- Безопасность - JWT аутентификация и авторизация на основе ролей
- Социальные взаимодействия - лайки, комментарии, отметки о прочтении
- Категоризация - гибкая система категорий документов
- Профили пользователей - персонализация с аватарами
- Аналитика - отслеживание статистики по документам

## Роли пользователей

| Роль               | Описание                           | Ключевые возможности                                      |
|--------------------|-----------------------------------|----------------------------------------------------------|
| Администратор      | Руководитель HR-отдела            | Полный доступ ко всем функциям системы, управление пользователями |
| HR-специалист      | Сотрудник HR-отдела               | Управление документами и категориями, просмотр статистики |
| Менеджер           | Руководитель специалистов         | Просмотр всех документов, управление доступом для подчиненных |
| Специалист         | Операционный сотрудник            | Просмотр доступных документов, взаимодействие с контентом |

## Архитектура системы

Система построена по микросервисной архитектуре с четким разделением ответственности. Каждый сервис следует единой слоеной архитектуре.

### Сервисы

| Сервис              | Порт    | Технологии                     | Описание                                       |
|---------------------|---------|--------------------------------|------------------------------------------------|
| API Gateway         | :8080   | Go, Reverse Proxy              | Единая точка входа, аутентификация, маршрутизация |
| User Service        | :8081   | Go, PostgreSQL, JWT            | Аутентификация, управление пользователями и ролями |
| Profile Service     | :8084   | Go, PostgreSQL, MinIO          | Управление профилями и аватарами пользователей |
| Category Service    | :8085   | Go, PostgreSQL                 | Управление категориями документов             |
| Document Service    | :8082   | Go, PostgreSQL                 | Основной агрегатор документов, оркестрация данных |
| File Storage Service| :8083   | Go, PostgreSQL, MinIO          | Хранение и управление файлами документов (PDF) |
| Interaction Service | :8086   | Go, PostgreSQL                 | Лайки, комментарии, отметки о прочтении       |

### Детальная структура сервисов

#### API Gateway (/api-gateway)
```
api-gateway/
├── cmd/main.go
├── internal/
│   ├── config/config.go
│   ├── middleware/auth.go
│   └── proxy/proxy.go
└── pkg/
```

#### User Service (/user-service)
```
user-service/
├── cmd/main.go
├── internal/
│   ├── handler/
│   │   ├── auth_handler.go
│   │   ├── user_handler.go
│   │   ├── auth_dto.go
│   │   ├── user_dto.go
│   │   ├── middleware.go
│   │   └── router.go
│   ├── service/
│   │   ├── auth_service.go
│   │   ├── user_service.go
│   │   └── notification_service.go
│   ├── repository/
│   │   ├── user_repository.go
│   │   └── postgres_user_repository.go
│   ├── models/user.go
│   ├── clients/profile_client.go
│   └── contextkeys/keys.go
├── migrations/
└── pkg/
```

#### Profile Service (/profile-service)
```
profile-service/
├── cmd/main.go
├── internal/
│   ├── handler/
│   │   ├── handler.go
│   │   ├── middleware.go
│   │   └── router.go
│   ├── service/
│   │   ├── profile_service.go
│   │   └── profile_service_test.go
│   ├── repository/
│   │   └── profile_repository.go
│   ├── models/profile.go
│   └── dto/profile.go
├── migrations/
└── pkg/
    └── minio/client.go
```

#### Category Service (/category-service)
```
category-service/
├── cmd/main.go
├── internal/
│   ├── handler/
│   │   ├── handler.go
│   │   ├── middleware.go
│   │   └── router.go
│   ├── service/service.go
│   ├── repository/
│   │   ├── repository.go
│   │   └── postgres.go
│   ├── models/category.go
│   └── dto/category_dto.go
├── migrations/
└── pkg/
```

#### Document Service (/document-service)
```
document-service/
├── cmd/main.go
├── internal/
│   ├── handler/
│   │   ├── handler.go
│   │   ├── middleware.go
│   │   └── router.go
│   ├── service/service.go
│   ├── repository/
│   │   ├── repository.go
│   │   └── document_postgres.go
│   ├── models/document.go
│   ├── dto/document_dto.go
│   ├── clients/
│   │   ├── category.go
│   │   ├── profile.go
│   │   ├── interaction.go
│   │   └── file_storage.go
│   └── contextkeys/keys.go
├── migrations/
└── pkg/
```

#### File Storage Service (/file-storage-service)
```
file-storage-service/
├── cmd/main.go
├── internal/
│   ├── handler/
│   │   ├── handler.go
│   │   ├── middleware.go
│   │   └── router.go
│   ├── service/service.go
│   ├── repository/
│   │   ├── repository.go
│   │   └── postgres.go
│   ├── storage/
│   │   ├── storage.go
│   │   └── minio.go
│   ├── models/file.go
│   └── dto/file_dto.go
├── migrations/
└── pkg/
```

#### Interaction Service (/interaction-service)
```
interaction-service/
├── cmd/main.go
├── internal/
│   ├── handler/
│   │   ├── handler.go
│   │   ├── middleware.go
│   │   └── router.go
│   ├── service/service.go
│   ├── repository/
│   │   ├── repository.go
│   │   └── postgres.go
│   ├── models/interaction.go
│   ├── clients/profile_client.go
│   └── contextkeys/keys.go
├── migrations/
└── pkg/
```

### Взаимодействие между сервисами

#### Схема взаимодействий
```
Frontend → API Gateway (:8080)
    ↓
Document Service (:8082) - основной агрегатор
    ↙       ↓       ↘         ↘
User      Profile   Category  File Storage   Interaction
Service   Service   Service   Service        Service
(:8081)   (:8084)   (:8085)   (:8083)        (:8086)
```

#### Ключевые интеграции

1. **Document Service → User Service**
   - Валидация JWT токенов
   - Проверка прав доступа пользователей

2. **Document Service → Category Service** (clients/category.go)
   - Получение информации о категориях
   - Валидация категорий при создании документов

3. **Document Service → Profile Service** (clients/profile.go)
   - Получение информации об авторах документов
   - Аватары пользователей для отображения

4. **Document Service → File Storage Service** (clients/file_storage.go)
   - Загрузка и управление файлами документов
   - Генерация ссылок для скачивания

5. **Document Service → Interaction Service** (clients/interaction.go)
   - Получение статистики (лайки, комментарии, просмотры)
   - Агрегация данных для списка документов

6. **User Service → Profile Service** (clients/profile_client.go)
   - Создание профиля при регистрации пользователя
   - Обновление информации о пользователе

7. **Interaction Service → Profile Service** (clients/profile_client.go)
   - Получение информации о пользователях для отображения в комментариях
   - Аватары пользователей в списках взаимодействий

## Быстрый старт

### Предварительные требования
- Docker & Docker Compose
- Go 1.24+ (для локальной разработки)

### Запуск проекта

```bash
# Клонирование репозитория
git clone <repository-url>
cd <project-folder>

# Настройка окружения
cp env-example .env
# Отредактируйте .env при необходимости

# Запуск всех сервисов
make up

# Или с пересборкой
make rebuild
```

### Проверка работоспособности

После запуска проверьте доступность сервисов:

```bash
# Проверка здоровья сервисов
curl http://localhost:8080/health
curl http://localhost:8081/health
curl http://localhost:8082/health
curl http://localhost:8083/health
curl http://localhost:8084/health
curl http://localhost:8085/health
curl http://localhost:8086/health
```

## Документация API

Каждый сервис предоставляет интерактивную Swagger документацию:

- API Gateway: http://localhost:8080/swagger/index.html
- User Service: http://localhost:8081/swagger/index.html
- Document Service: http://localhost:8082/swagger/index.html
- File Storage Service: http://localhost:8083/swagger/index.html
- Profile Service: http://localhost:8084/swagger/index.html
- Category Service: http://localhost:8085/swagger/index.html
- Interaction Service: http://localhost:8086/swagger/index.html

## Конфигурация

### Основные переменные окружения (.env)

```env
# Общие настройки
JWT_SECRET=my_super_secret_key_that_is_long_and_secure
ENV_MODE=dev

# База данных PostgreSQL
DB_HOST=postgres_db
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password
DB_NAME=team2db

# MinIO (хранение файлов)
MINIO_ENDPOINT=minio:9000
MINIO_ACCESS_KEY_ID=minioadmin
MINIO_SECRET_ACCESS_KEY=minioadmin
MINIO_USE_SSL=false

# Порты сервисов
API_GATEWAY_PORT=8080
USER_SERVICE_PORT=8081
DOCUMENT_SERVICE_PORT=8082
FILE_STORAGE_PORT=8083
PROFILE_SERVICE_PORT=8084
CATEGORY_SERVICE_PORT=8085
INTERACTION_SERVICE_PORT=8086
```

## Разработка

### Структура проекта

```
team2-backend/
├── api-gateway/              # Единая точка входа
├── user-service/             # Аутентификация и пользователи
├── profile-service/          # Профили и аватары
├── category-service/         # Категории документов
├── document-service/         # Основной сервис документов
├── file-storage-service/     # Хранение файлов
├── interaction-service/      # Взаимодействия
├── docker-compose.yml        # Оркестрация контейнеров
├── Makefile                  # Утилиты разработки
└── .env                      # Конфигурация
```

### Локальная разработка

```bash
# Запуск конкретного сервиса
make up service=user-service

# Локальный запуск без Docker
cd user-service
go mod tidy
go run ./cmd/main.go

# Запуск с hot reload (air)
air

# Генерация Swagger документации
swag init -g cmd/main.go

# Запуск тестов
go test ./...
```

### Добавление нового сервиса

1. Создайте директорию сервиса
2. Реализуйте слоеную архитектуру:
   - cmd/main.go - точка входа
   - internal/handler/ - HTTP обработчики
   - internal/service/ - бизнес-логика
   - internal/repository/ - работа с БД
   - internal/models/ - модели данных
3. Добавьте Dockerfile
4. Обновите docker-compose.yml
5. Добавьте миграции БД

## База данных

### Миграции

Миграции применяются автоматически при запуске сервисов. Для ручного управления:

```bash
# Создание новой миграции
migrate create -ext sql -dir migrations -seq migration_name

# Применение миграций
make migrate

# Откат миграций
make migrate-down
```

### Основные таблицы

- users - пользователи и роли
- profiles - профили пользователей
- categories - категории документов
- documents - метаданные документов
- files - информация о файлах
- likes, comments, read_status - взаимодействия

## Безопасность

### Аутентификация
- JWT токены с секретным ключом
- Время жизни токенов: 24 часа
- Password-based аутентификация

### Авторизация
- Ролевая модель доступа (RBAC)
- Проверка прав на уровне API эндпоинтов
- Валидация ownership для операций

### Защита данных
- Хеширование паролей (bcrypt)
- Валидация входных данных
- SQL injection protection
- File upload validation

## Deployment

### Production окружение

```bash
# Продакшен сборка
docker-compose -f docker-compose.prod.yml build

# Запуск в production
docker-compose -f docker-compose.prod.yml up -d

# Миграции базы данных
make migrate
```

### Environment Configuration

```env
# Production настройки
ENV_MODE=production
JWT_SECRET=<production-secret-key>
DB_HOST=<production-db-host>
MINIO_ENDPOINT=<production-minio-host>
```

### Мониторинг и логи

```bash
# Просмотр логов
docker-compose logs -f

# Мониторинг ресурсов
docker stats

# Health checks
curl http://localhost:8080/health
```

## Тестирование

### Запуск тестов

```bash
# Все тесты
go test ./...

# Тесты с покрытием
go test -cover ./...

# Интеграционные тесты
go test -tags=integration ./...
```

### Тестовое окружение

```bash
# Запуск тестовой среды
docker-compose -f docker-compose.test.yml up -d

# Запуск тестов
go test -v ./...
```

## Мониторинг и логи

### Health checks

```bash
# Проверка здоровья сервисов
curl http://localhost:8080/health
# Response: {"status":"healthy","timestamp":"2024-01-15T10:00:00Z"}
```

### Логирование

- Structured logging в JSON формате
- Уровни логирования: DEBUG, INFO, WARN, ERROR
- Rotating log files

## CI/CD

### GitLab Pipeline

```yaml
stages:
  - test
  - build
  - deploy

test:
  stage: test
  script:
    - go test ./...
    - go vet ./...

build:
  stage: build
  script:
    - docker build -t $CI_REGISTRY_IMAGE:$CI_COMMIT_SHA .

deploy:
  stage: deploy
  script:
    - docker push $CI_REGISTRY_IMAGE:$CI_COMMIT_SHA
    - kubectl set image deployment/app app=$CI_REGISTRY_IMAGE:$CI_COMMIT_SHA
```

## Troubleshooting

### Распространенные проблемы

1. **Сервисы не запускаются**
   ```bash
   # Проверка логов
   docker-compose logs [service-name]
   
   # Проверка конфигурации
   docker-compose config
   ```

2. **Проблемы с базой данных**
   ```bash
   # Проверка подключения к БД
   docker-compose exec postgres_db psql -U postgres -d team2db
   
   # Проверка миграций
   docker-compose exec [service] ./migrate status
   ```

3. **Проблемы с MinIO**
   ```bash
   # Доступ к MinIO UI
   http://localhost:9001
   # Логин: minioadmin, Пароль: minioadmin
   ```

## Поддержка

### Полезные команды

```bash
# Полная пересборка
make rebuild

# Остановка всех сервисов
make down

# Просмотр логов конкретного сервиса
make logs service=user-service

# Запуск миграций
make migrate

# Очистка (контейнеры, volumes, образы)
make clean
```

### Документация

- ТЗ проекта: docs/technical-specification.pdf
- API Documentation: http://localhost:8080/swagger/index.html
- Архитектурные решения: docs/architecture-decisions.md
- Гайд по разработке: docs/development-guide.md

## Лицензия

Этот проект является частью образовательной программы IT Camp 2025.

---

Team 2 Backend - мощная, масштабируемая система для управления корпоративными документами с современной микросервисной архитектурой.