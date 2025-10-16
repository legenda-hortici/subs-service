# 1️⃣ Этап сборки
FROM golang:1.25 AS builder

WORKDIR /app

# Копируем модули и скачиваем зависимости
COPY go.mod go.sum ./
RUN go mod download

# Копируем весь проект
COPY . .

# Собираем бинарник
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o subs-service ./cmd/subs-service/main.go

# 2️⃣ Минимальный образ для запуска
FROM alpine:latest

# Устанавливаем сертификаты для HTTPS
RUN apk add --no-cache ca-certificates

WORKDIR /app

# Копируем бинарник из builder
COPY --from=builder /app/subs-service .

# Копируем конфиг и .env в контейнер
COPY ./configs ./configs
COPY ./.env ./.env
COPY ./internal/migrations ./internal/migrations

# Экспонируем порт
EXPOSE 8000

# Переменная окружения для пути к конфигу
ENV CONFIG_PATH=/app/configs/service_config.yaml

# Запуск сервиса
CMD ["./subs-service"]
