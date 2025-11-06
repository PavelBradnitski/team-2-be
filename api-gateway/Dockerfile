# --- Этап сборки ---
FROM golang:1.24-alpine AS builder
WORKDIR /app
# --- Копируем все необходимые файлы СЕРВИСА ---

COPY go.mod go.sum ./

COPY vendor/ ./vendor/

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -mod=vendor -a -installsuffix cgo -o api-gateway-server ./cmd/main.go

# --- Финальный образ ---
FROM scratch
WORKDIR /app

COPY --from=builder /app/api-gateway-server .

EXPOSE 8000

CMD ["./api-gateway-server"]