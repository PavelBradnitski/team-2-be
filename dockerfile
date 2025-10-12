# --- Этап 1: Сборщик (Builder) ---
FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o auth-server ./user-service/cmd/main.go


# --- Этап 2: Финальный образ ---
FROM scratch

WORKDIR /app

COPY --from=builder /app/auth-server .

COPY --from=builder /app/migrations ./migrations

COPY .env .env

EXPOSE 8080

CMD ["./auth-server"]