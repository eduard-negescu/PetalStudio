# syntax=docker/dockerfile:1

# ── Build ──────────────────────────────────────────────────────────
FROM golang:1.27-alpine AS build

WORKDIR /src
ENV CGO_ENABLED=0 \
    GOTOOLCHAIN=auto

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Regenerate templ output so the image never ships a stale template.
RUN go install github.com/a-h/templ/cmd/templ@v0.3.1118 \
 && /go/bin/templ generate

RUN go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server \
 && go build -trimpath -ldflags="-s -w" -o /out/seed ./cmd/seed

# ── Runtime ────────────────────────────────────────────────────────
FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata \
 && addgroup -S app \
 && adduser -S -G app app

ENV TZ=Europe/Bucharest

WORKDIR /app

COPY --from=build /out/server /out/seed /app/
COPY docker/entrypoint.sh /app/entrypoint.sh

RUN chmod 0755 /app/entrypoint.sh /app/server /app/seed \
 && chown -R app:app /app

USER app

EXPOSE 8080

HEALTHCHECK --interval=15s --timeout=5s --start-period=25s --retries=5 \
  CMD wget -qO- http://127.0.0.1:8080/healthz >/dev/null || exit 1

ENTRYPOINT ["/app/entrypoint.sh"]
