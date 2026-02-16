# Build stage
FROM golang:1.25.7 AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o main ./cmd/main.go

# Final stage - scratch image (minimal)
FROM scratch

WORKDIR /app

# Copy the binary from builder stage
COPY --from=builder /app/main .

# Set entrypoint
ENTRYPOINT ["./main"]