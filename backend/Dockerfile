# syntax=docker/dockerfile:1

# ── Dev stage: hot-reload friendly, mounts code via volume ─────
FROM golang:1.24-alpine AS dev
WORKDIR /app
RUN apk add --no-cache git ca-certificates
COPY go.mod go.sum* ./
RUN go mod download || true
COPY . .
EXPOSE 8080
CMD ["go", "run", "./cmd/api"]

# ── Builder stage ─────────────────────────────────────────────
FROM golang:1.24-alpine AS builder
WORKDIR /app
RUN apk add --no-cache git ca-certificates
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/api ./cmd/api
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/worker ./cmd/worker

# ── Production: minimal runtime image ─────────────────────────
FROM alpine:3.20 AS prod
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=builder /out/api /app/api
COPY --from=builder /out/worker /app/worker
EXPOSE 8080
CMD ["/app/api"]
