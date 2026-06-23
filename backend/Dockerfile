# syntax=docker/dockerfile:1

# --- build stage ---------------------------------------------------------
FROM golang:1.26-alpine AS build
WORKDIR /src

# Cache dependencies.
COPY go.mod go.sum ./
RUN go mod download

# Build a fully static binary (modernc.org/sqlite is pure Go — no CGO needed).
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o /out/server ./cmd/server

# --- runtime stage -------------------------------------------------------
FROM alpine:3.20
# CA certificates are needed only if OPENAI_API_KEY is set (HTTPS to OpenAI).
RUN apk add --no-cache ca-certificates && adduser -D -u 10001 appuser

WORKDIR /app
COPY --from=build /out/server /app/server
# Writable directory for the SQLite database (mount a volume here).
RUN mkdir -p /data && chown appuser /data
USER appuser

ENV PORT=8080 \
    DATABASE_PATH=/data/reports.db
EXPOSE 8080
ENTRYPOINT ["/app/server"]
