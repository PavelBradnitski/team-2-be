# --- Этап сборки ---
FROM golang:1.24-alpine AS builder
WORKDIR /app

# Копируем go.mod/sum и vendor нашего сервиса
# Пути указаны относительно контекста сборки (корня проекта)
COPY api-gateway/go.mod api-gateway/go.sum ./
COPY api-gateway/vendor/ ./vendor/

# Копируем все исходники нашего сервиса
COPY api-gateway/ ./

# Собираем статичный бинарник для Linux
# Путь к main.go - ./main.go, так как мы скопировали все в /app
RUN CGO_ENABLED=0 GOOS=linux go build -mod=vendor -a -installsuffix cgo -o api-gateway-server ./cmd/main.go

# --- Финальный, минимальный образ ---
FROM scratch
WORKDIR /app

# Копируем только скомпилированный бинарник из этапа сборки
COPY --from=builder /app/api-gateway-server .

# Gateway будет слушать на порту 8000 (или тот, что в .env)
EXPOSE 8000

# Команда для запуска нашего сервера
CMD ["./api-gateway-server"]