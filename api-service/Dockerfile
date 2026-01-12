# Build stage
FROM golang:1.25.1-alpine AS builder

WORKDIR /app

# Кэшируем зависимости
COPY go.mod go.sum ./
RUN go mod download

# Копируем код
COPY . .

# Билдим бинарник api-service
RUN go build -o /api-service .

# Финальный образ
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/

COPY --from=builder /api-service .

EXPOSE 8080

CMD ["./api-service"]