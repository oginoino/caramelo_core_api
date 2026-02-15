FROM golang:1.24-alpine AS base
WORKDIR /app
RUN go install github.com/air-verse/air@v1.61.7
COPY go.mod go.sum ./
RUN go mod download

FROM base AS dev
CMD ["air", "-c", ".air.toml"]

FROM base AS builder
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o main ./cmd/server/main.go

FROM alpine:latest AS prod
WORKDIR /app
COPY --from=builder /app/main .
EXPOSE 8081
CMD ["./main"]
