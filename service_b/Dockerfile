# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy go mod file
COPY go.mod ./

# Copy service source code
COPY service_b/ ./service_b/

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -o /service_b ./service_b

# Runtime stage
FROM alpine:latest

WORKDIR /

# Copy binary from builder
COPY --from=builder /service_b /service_b

EXPOSE 8081

# Set environment variable to connect to service_a container
ENV SERVICE_A_HOST=service_a

CMD ["/service_b"]
