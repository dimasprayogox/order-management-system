# Build stage
FROM golang:1.27-alpine AS builder

ENV GOTOOLCHAIN=auto

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/server ./cmd/server && \
    CGO_ENABLED=0 GOOS=linux go build -o /bin/migrate ./cmd/migrate

# Test stage (used by docker compose --profile test)
FROM builder AS tester

CMD ["go", "test", "-count=1", "-v", "./..."]

# Runtime stage
FROM alpine:3.22 AS runtime

RUN apk add --no-cache ca-certificates tzdata && \
    adduser -D -H -u 10001 appuser

WORKDIR /app

COPY --from=builder /bin/server ./server
COPY --from=builder /bin/migrate ./migrate

USER appuser

EXPOSE 8080

CMD ["./server"]
