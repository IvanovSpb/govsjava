# Стадия сборки
FROM golang:1.22-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /go-microservice main.go

# Стадия рантайма
FROM alpine:3.20

WORKDIR /app

COPY --from=builder /go-microservice /usr/local/bin/go-microservice

ENV PORT=8080

EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/go-microservice"]