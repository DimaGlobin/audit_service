# =============================================================================
# Stage 1: Build
# =============================================================================
FROM golang:1.23-alpine AS builder

RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s" \
    -o /app/bin/audit-service \
    ./cmd/server/main.go

# =============================================================================
# Stage 2: Test
# =============================================================================
FROM builder AS tester

RUN go test -v -race ./...

# =============================================================================
# Stage 3: Production image
# =============================================================================
FROM alpine:3.19 AS production

RUN apk add --no-cache ca-certificates tzdata

RUN addgroup -g 1000 appgroup && \
    adduser -u 1000 -G appgroup -D appuser

WORKDIR /app

COPY --from=builder /app/bin/audit-service /app/audit-service
COPY --from=builder /app/config /app/config
COPY --from=builder /app/migrations /app/migrations

RUN chown -R appuser:appgroup /app

USER appuser

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

ENTRYPOINT ["/app/audit-service"]
CMD ["-env=prod"]

