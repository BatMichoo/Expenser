# --- STAGE 1: Builder ---
FROM golang:1.27-alpine@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /app/bin/web-app ./cmd

# --- STAGE 2: Runner ---
FROM alpine:3.25@sha256:69447917796609cfd4bc55d0e4989e311549510ca3c5ee4eb768e25dce5f78bc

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
