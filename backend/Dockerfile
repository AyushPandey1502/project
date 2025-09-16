# Stage 1: Build
FROM golang:1.21-alpine AS builder
WORKDIR /app

# Copy go.mod and go.sum first
COPY go.mod go.sum ./

# Download dependencies
RUN go mod tidy
RUN go mod download

# Copy all source code
COPY . .

# Build the application
RUN go build -o main ./cmd/server

# Stage 2: Final image
FROM alpine:latest
RUN apk --no-cache add ca-certificates
# RUN npm install -g vite
WORKDIR /root/

# Copy built binary and migrations
COPY --from=builder /app/main .
COPY --from=builder /app/migrations ./migrations

# Create upload directory
RUN mkdir -p /app/uploads

CMD ["./main"]
 
