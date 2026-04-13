# Build stage
FROM golang:1.25-alpine AS builder

# Add build tools and ca-certificates
RUN apk add --no-cache git ca-certificates

WORKDIR /build

# Pre-fetch dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source and build
COPY . .
RUN CGO_ENABLED=0 go build -o go-bills-api .

# Final stage
FROM alpine:latest
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=builder /build/go-bills-api .

# Expose port 8080
EXPOSE 8080

CMD ["./go-bills-api"]
