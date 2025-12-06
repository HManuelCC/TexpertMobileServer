## Multi-stage build for GO service
# Builder stage
FROM golang:1.24-alpine AS builder
WORKDIR /src

# Faster, reproducible builds
COPY go.mod .
COPY go.sum .
RUN --mount=type=cache,target=/go/pkg/mod \
	go mod download

# Copy the rest of the source
COPY . .

# Build statically linked binary
RUN --mount=type=cache,target=/go/pkg/mod \
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/app ./cmd

# Runtime stage
FROM alpine:3.20
RUN apk add --no-cache ca-certificates
WORKDIR /app

# Copy binary
COPY --from=builder /out/app /app/app

# Optional: copy .env if present at build time (used by godotenv)
# If you prefer to inject vars at run-time, use: docker run --env-file .env ...
COPY .env /app/.env

# No ports exposed (service is a client that dials out)
ENTRYPOINT ["/app/app"]
