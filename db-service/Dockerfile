# Build stage
FROM golang:1.25.1-alpine AS builder

WORKDIR /app

# Кэшируем зависимости
COPY go.mod go.sum ./
RUN go mod download

# Копируем код
COPY . .

# Билдим бинарник (предполагаю, что main в cmd/db-service/main.go)
# Если main в корне — замени на ./...
RUN go build -o /db-service 

# Финальный минимальный образ
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/

COPY --from=builder /db-service .

# Порт, который слушает приложение (должен совпадать с http.ListenAndServe в коде)
EXPOSE 8001

CMD ["./db-service"]