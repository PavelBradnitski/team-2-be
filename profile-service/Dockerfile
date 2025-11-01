# Используем официальный образ Go с Alpine Linux. Он содержит все необходимые инструменты для сборки.
FROM golang:1.25-alpine AS builder

# Устанавливаем рабочую директорию внутри контейнера
WORKDIR /app

# Копируем файлы go.mod и go.sum для кэширования зависимостей.
# Docker будет выполнять следующий шаг (go mod download) только если эти файлы изменились.
COPY profile-service/go.mod profile-service/go.sum ./

COPY profile-service/vendor/ ./vendor/

# Копируем весь остальной исходный код в контейнер
COPY profile-service/. .

COPY profile-service/db/migrations ./migrations
# Собираем приложение.
# CGO_ENABLED=0 создает статичный бинарник без зависимостей от системных C-библиотек.
# GOOS=linux указывает, что мы собираем приложение для Linux (т.к. контейнер работает на Linux).
# -o /profile-service указывает, что скомпилированный файл будет называться profile-service и лежать в корне.
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o profile-server .

# Используем минималистичный образ Alpine. Он весит ~5MB.
# Образ "scratch" еще меньше, но в Alpine есть shell и root-сертификаты, что полезнее.
FROM alpine:latest

# Устанавливаем рабочую директорию
WORKDIR /

# Копируем ТОЛЬКО скомпилированный бинарник из этапа 'builder'.
# Никакого исходного кода Go или инструментов сборки в финальном образе не будет.
COPY --from=builder /app/profile-server .

# Копируем папку с миграциями
COPY --from=builder /app/migrations ./migrations

# Сообщаем Docker, что наше приложение будет слушать порт 8080
EXPOSE 8084

# Команда для запуска нашего приложения при старте контейнера
CMD ["./profile-server"]
