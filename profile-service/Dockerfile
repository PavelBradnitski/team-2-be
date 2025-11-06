# Используем официальный образ Go с Alpine Linux. Он содержит все необходимые инструменты для сборки.
FROM golang:1.25-alpine AS builder

WORKDIR /app

# --- Копируем все необходимые файлы СЕРВИСА ---

COPY go.mod go.sum ./

COPY vendor/ ./vendor/

COPY . .

COPY migrations ./migrations

RUN CGO_ENABLED=0 GOOS=linux go build -mod=vendor -a -installsuffix cgo -o profile-server ./cmd/main.go

# --- Финальный образ ---
FROM scratch

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /app

COPY --from=builder /app/profile-server .

COPY --from=builder /app/migrations ./migrations

EXPOSE 8084
CMD ["./profile-server"]
