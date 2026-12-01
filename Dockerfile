# syntax=docker/dockerfile:1

# ---- build stage ----
FROM golang:1.26.11 AS builder
WORKDIR /src

# Download modules first so this layer is cached until go.mod/go.sum change
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/mealbot ./cmd/mealbot

# ---- runtime stage ----
# distroless/static has CA certificates (needed to fetch the Auth0 JWKS and call Mailgun) and a non-root user
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app

COPY --from=builder /out/mealbot /app/bin/mealbot
COPY static/ /app/static/
COPY --chown=nonroot:nonroot csv/ /app/csv/
COPY schema.sql /app/schema.sql

ENV PORT=8080 \
    STATIC_DIR=/app/static

EXPOSE 8080
USER nonroot:nonroot

# Subcommands: `docker run <image> pair` and `docker run <image> migrate`
ENTRYPOINT ["/app/bin/mealbot"]
