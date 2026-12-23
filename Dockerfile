# ---------- Frontend: React 19 + TypeScript + Vite 8 ----------
FROM node:24-alpine AS frontend
WORKDIR /src/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# ---------- Backend: Go 1.26 (net/http) ----------
FROM golang:1.26-alpine AS backend
WORKDIR /src/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/server .

# ---------- Runtime ----------
FROM alpine:3.21
RUN apk add --no-cache ca-certificates wget \
 && addgroup -S app && adduser -S app -G app \
 && mkdir -p /app/data/uploads \
 && chown -R app:app /app
WORKDIR /app
COPY --from=backend /out/server /app/server
COPY --from=frontend /src/frontend/dist /app/frontend/dist
USER app
ENV PORT=8080 \
    UPLOAD_DIR=/app/data/uploads \
    STATIC_DIR=/app/frontend/dist
EXPOSE 8080
HEALTHCHECK --interval=15s --timeout=5s --start-period=20s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8080/api/health || exit 1
ENTRYPOINT ["/app/server"]
