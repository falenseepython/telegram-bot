FROM golang:1.21-alpine AS builder

WORKDIR /app

# Копируем go mod файлы
COPY go.mod go.sum ./
RUN go mod download

# Копируем исходный код
COPY . .

# Собираем бинарный файл
RUN CGO_ENABLED=0 GOOS=linux go build -o bot main.go

# Используем alpine для финального образа
FROM alpine:latest

WORKDIR /root/

# Копируем бинарный файл
COPY --from=builder /app/bot .

# Запускаем бота
CMD ["./bot"]
