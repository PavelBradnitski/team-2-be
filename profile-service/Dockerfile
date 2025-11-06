# Используем официальный образ Go с Alpine Linux. Он содержит все необходимые инструменты для сборки.
FROM golang:1.25-alpine AS builder

WORKDIR /app

# --- Копируем все необходимые файлы ОТНОСИТЕЛЬНО КОРНЯ ПРОЕКТА ---

COPY profile-service/go.mod profile-service/go.sum ./

COPY profile-service/vendor/ ./vendor/

COPY profile-service/ ./

# Скачиваем зависимости
RUN go mod download

RUN CGO_ENABLED=0 GOOS=linux go build -mod=vendor -a -installsuffix cgo -o profile-server ./cmd/main.go

# --- Финальный образ ---
FROM scratch

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /app

# Копируем бинарник
COPY --from=builder /app/profile-server .

# Копируем миграции
COPY --from=builder /app/migrations ./migrations

EXPOSE 8084
CMD ["./profile-server"]
