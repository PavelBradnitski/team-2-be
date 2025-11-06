FROM golang:1.24-alpine AS builder
WORKDIR /app

# Копируем все файлы из profile-service
COPY profile-service/ ./

# Скачиваем зависимости
RUN go mod download

# Собираем приложение
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o profile-server ./cmd/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /app

# Копируем бинарник
COPY --from=builder /app/profile-server .

# Копируем миграции
COPY --from=builder /app/migrations ./migrations

EXPOSE 8084
CMD ["./profile-server"]