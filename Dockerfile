# Start from the official Golang image to build the binary.
FROM golang:1.24-alpine AS builder

# Set the Current Working Directory inside the container
WORKDIR /app

# Copy go mod and sum files
COPY go.mod go.sum ./

# Download all dependencies. Dependencies will be cached if the go.mod and go.sum files are not changed
RUN go mod download

# Copy the source from the current directory to the Working Directory inside the container
COPY . .

# Install certs in builder stage
RUN apk --no-cache add ca-certificates

# Build the Go app
RUN CGO_ENABLED=0 GOOS=linux go build -o partner-service ./cmd/server

######## Start a new stage from scratch #######
FROM scratch

WORKDIR /app

# Copy CA certificates from builder
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copy the Pre-built binary from the previous stage
COPY --from=builder /app/partner-service .


# Copy the Pre-built binary from the previous stage
COPY --from=builder /app/partner-service .

# Expose port 8080 to the outside world
EXPOSE 8080

# Command to run the executable
CMD ["./partner-service"]
