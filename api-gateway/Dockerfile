# --- Этап сборки ---
FROM golang:1.24-alpine AS builder
WORKDIR /app
# --- Копируем все необходимые файлы ОТНОСИТЕЛЬНО КОРНЯ ПРОЕКТА ---

COPY api-gateway/go.mod api-gateway/go.sum ./

COPY api-gateway/vendor/ ./vendor/

COPY api-gateway/ ./

RUN CGO_ENABLED=0 GOOS=linux go build -mod=vendor -a -installsuffix cgo -o api-gateway-server ./cmd/main.go

# --- Финальный образ ---
FROM scratch
WORKDIR /app

COPY --from=builder /app/api-gateway-server .

EXPOSE 8000

CMD ["./api-gateway-server"]