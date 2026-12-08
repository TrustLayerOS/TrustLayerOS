# ─── Go API server ───────────────────────────────────────────────────────────
FROM golang:1.27.4-alpine AS builder

WORKDIR /app

# Cache dependencies
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build API binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /bin/api ./cmd/api

# Build Worker binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /bin/worker ./cmd/worker

# ─── API runtime image ───────────────────────────────────────────────────────
FROM alpine:3.23 AS api

RUN apk add --no-cache ca-certificates tzdata wget
WORKDIR /app

COPY --from=builder /bin/api /app/api

EXPOSE 8080
ENTRYPOINT ["/app/api"]

# ─── Worker runtime image ────────────────────────────────────────────────────
FROM alpine:3.23 AS worker

RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app

COPY --from=builder /bin/worker /app/worker

ENTRYPOINT ["/app/worker"]
