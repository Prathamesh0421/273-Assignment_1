# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy go mod file
COPY go.mod ./

# Copy service source code
COPY service_a/ ./service_a/

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -o /service_a ./service_a

# Runtime stage
FROM alpine:latest

WORKDIR /

# Copy binary from builder
COPY --from=builder /service_a /service_a

EXPOSE 8080

CMD ["/service_a"]
