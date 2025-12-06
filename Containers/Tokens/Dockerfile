## Multi-stage build for Tokens service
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
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/tokens ./

# Runtime stage
FROM alpine:3.20
RUN apk add --no-cache ca-certificates
WORKDIR /app

# Copy binary
COPY --from=builder /out/tokens /app/tokens

# No ports exposed (service is a client that dials out)
ENTRYPOINT ["/app/tokens"]
