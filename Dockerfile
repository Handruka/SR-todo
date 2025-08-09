FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o sr-todo main.go

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/sr-todo .

EXPOSE 3000

CMD ["./sr-todo"]
