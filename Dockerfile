# Build stage
FROM golang:1.27.4-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build API executable
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/api ./cmd/api

# Build indexer executable
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/sync ./cmd/sync


# Runtime stage
FROM alpine:3.24

WORKDIR /app

COPY --from=builder /out/api /app/api
COPY --from=builder /out/sync /app/sync

EXPOSE 8080
CMD ["/app/api"]