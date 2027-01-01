# --- STAGE 1: Builder ---
FROM golang:1.27-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /app/bin/web-app ./cmd

# --- STAGE 2: Runner ---
FROM alpine:3.25@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e

# pdftotext reads the text of PDF receipts (sent to Gemini as text: a long
# receipt on one tall PDF page is unreadable as a picture).
RUN apk add --no-cache poppler-utils

WORKDIR /app
# go build makes the binary executable and COPY keeps its mode, so no chmod.
COPY --from=builder /app/bin/web-app .

# Templates, static files, translations and migrations are built into the
# binary (go:embed), so nothing else is copied.

# Run as an unprivileged user: the app only reads its files, and pdftotext
# parses untrusted PDFs.
RUN addgroup -S app && adduser -S -G app -H app
USER app

EXPOSE 8080

CMD ["./web-app"]
