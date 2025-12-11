# Build stage
FROM golang:1.25-trixie AS builder

WORKDIR /build

# Copy go workspace files
COPY go.work go.work.sum ./

# Copy shared modules
COPY shared/ ./shared/

# Copy all service modules (required by go.work)
COPY services/api-auth/ ./services/api-auth/
COPY services/api-posts/ ./services/api-posts/
COPY services/api-users/ ./services/api-users/
COPY services/api-venues/ ./services/api-venues/

# Build the application
WORKDIR /build/services/api-users
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/api ./cmd/api

# Runtime stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

COPY --from=builder /app/api .

EXPOSE 8080

CMD ["./api"]
