# 1. Use a recent Go toolchain
FROM golang:1.24 AS builder

# 2. Set working directory inside container
WORKDIR /app

# 3. Copy go.mod and go.sum and download deps
COPY go.mod go.sum ./
RUN go mod download

# 4. Copy *all* source files (including subdirectories)
COPY . .

# 5. Build a static binary for Linux
RUN CGO_ENABLED=0 GOOS=linux go build -o myapp .

# Final minimal runtime image
FROM alpine:latest

# Install CA certificates
RUN apk --no-cache add ca-certificates

# 7. Copy the built binary
COPY --from=builder /app/myapp /myapp

# 8. Run it
ENTRYPOINT ["/myapp"]
