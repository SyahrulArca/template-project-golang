############### STEP 1 ###############

# Builder — keep the Go minor in sync with go.mod
FROM golang:1.26-alpine AS builder

RUN apk add --no-cache ca-certificates git

WORKDIR /app

# Cache Go modules
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY . .

RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg/mod \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o go-template-shrl .

############### STEP 2 ###############

# Distribution
FROM alpine:3 AS final

RUN apk add --no-cache tzdata ca-certificates \
    && adduser -D -H -u 10001 app \
    && mkdir -p /app/logs && chown -R app:app /app

WORKDIR /app

COPY --from=builder /app/go-template-shrl /app/go-template-shrl
COPY --from=builder /app/migrations /app/migrations

USER app

EXPOSE 8080

# 503 (required dependency down) fails the check; 200 degraded passes.
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
    CMD wget -q -O /dev/null http://127.0.0.1:${APP_PORT:-8080}/health || exit 1

# Migrations: docker compose run --rm app migrate up
ENTRYPOINT ["/app/go-template-shrl"]
CMD ["server"]
