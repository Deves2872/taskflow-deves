# ---------- BUILD STAGE ----------
FROM golang:1.26-alpine AS builder

WORKDIR /app

# Install git (needed for modules sometimes)
RUN apk add --no-cache git

# Install swag
RUN go install github.com/swaggo/swag/cmd/swag@latest

# 🔥 FIX: Add swag to PATH
ENV PATH=$PATH:/go/bin

# Cache dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY . .

RUN swag init -g cmd/server/main.go --parseInternal

# Build static binary (important for small image)
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o app ./cmd/server

# ---------- MIGRATE STAGE ----------
FROM alpine:latest AS migrate

RUN apk add --no-cache curl

RUN curl -L https://github.com/golang-migrate/migrate/releases/download/v4.17.0/migrate.linux-amd64.tar.gz \
        | tar xvz && mv migrate /usr/local/bin/migrate

# ---------- FINAL RUNTIME ----------
FROM alpine:latest

WORKDIR /app

# Copy binary
COPY --from=builder /app/app .

# Copy migrate
COPY --from=migrate /usr/local/bin/migrate /usr/local/bin/migrate

# Copy migrations
COPY migrations ./migrations

# Optional: create non-root user (bonus points)
RUN adduser -D appuser
USER appuser

EXPOSE 8080

CMD ["sh", "-c", "migrate -path ./migrations -database $DATABASE_URL up && ./app"]