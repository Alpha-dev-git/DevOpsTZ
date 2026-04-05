# Сборка бинарника
FROM golang:1.22-alpine AS builder 
WORKDIR /app
COPY . .
RUN go mod init backend && echo "go 1.22" >> go.mod
RUN CGO_ENABLED=0 go build -o app

# Создание образа
FROM alpine:3.19
WORKDIR /app
RUN adduser -D alpha
COPY --from=builder /app/app .
USER alpha
EXPOSE 8080
CMD ["./app"]