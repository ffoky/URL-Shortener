FROM golang:1.26-alpine AS builder

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /app/shortener ./cmd/shortener

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/shortener /app/shortener
COPY config /app/config
COPY frontend /app/frontend

EXPOSE 8080

ENTRYPOINT ["/app/shortener"]