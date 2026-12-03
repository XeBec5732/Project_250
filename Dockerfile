# ---------- build stage ----------
FROM golang:1.24-alpine AS build
WORKDIR /src/backend
COPY backend/go.mod backend/go.sum* ./
COPY backend/ ./
# go mod tidy resolves dependencies (pgx, x/crypto) and writes go.sum if missing
RUN go mod tidy && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server .

# ---------- runtime stage ----------
FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata && adduser -D -u 10001 app
WORKDIR /app
COPY --from=build /out/server /app/server
COPY frontend/ /app/frontend/
COPY database/ /app/database/
RUN mkdir -p /app/uploads && chown -R app:app /app/uploads
USER app
ENV FRONTEND_DIR=/app/frontend \
    MIGRATIONS_DIR=/app/database/migrations \
    SEED_DIR=/app/database/seed \
    UPLOAD_DIR=/app/uploads \
    PORT=8080 \
    TZ=Asia/Dhaka
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s CMD wget -qO- http://localhost:8080/api/health || exit 1
CMD ["/app/server"]
