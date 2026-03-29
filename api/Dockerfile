# ── Build Stage ───────────────────────────────────────────────────────────────
FROM golang:1.23-alpine AS builder

# CGO is not needed for this service
ENV CGO_ENABLED=0 GOOS=linux GOARCH=amd64

WORKDIR /src

# Download modules first (layer-cached unless go.mod/go.sum change)
COPY go.mod go.sum ./
RUN go mod download

# Copy source and build
COPY . .
RUN go build -ldflags="-s -w" -o /fraud-sense-api ./api/main.go

# ── Runtime Stage ─────────────────────────────────────────────────────────────
FROM alpine:3.19 AS runtime

# CA certs needed for HTTPS outbound calls
RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app
COPY --from=builder /fraud-sense-api ./fraud-sense-api
COPY frontend ./frontend

EXPOSE 8080

ENTRYPOINT ["./fraud-sense-api"]
