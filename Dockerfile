# ================================
# -------- Build Stage ----------
# ================================
FROM golang:1.25-alpine AS builder

# Set working directory
WORKDIR /app

# Install git (needed for private modules or go mod download)
RUN apk add --no-cache git

# Enable Go modules
ENV GO111MODULE=on

# Copy go mod files first (better layer caching)
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build binary (static build, small size)
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w" -o server .


# ================================
# -------- Run Stage ------------
# ================================
FROM alpine:3.19

WORKDIR /app

# Install ca-certificates & tzdata
RUN apk --no-cache add ca-certificates tzdata

# Set timezone
ENV TZ=Asia/Jakarta

# Copy compiled binary
COPY --from=builder /app/server .

# Expose app port
EXPOSE 8082

# Run binary
CMD ["./server"]
