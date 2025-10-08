# Multi-stage build для Navorate Mail Server

# Stage 1: Build frontend
FROM node:18-alpine AS frontend-builder

WORKDIR /app
COPY package*.json ./
RUN npm ci --only=production

COPY src/ ./src/
COPY public/ ./public/
COPY index.html ./
COPY vite.config.js ./

RUN npm run build

# Stage 2: Build backend
FROM golang:1.21-alpine AS backend-builder

WORKDIR /app
COPY mail-server/go.mod mail-server/go.sum ./
RUN go mod download

COPY mail-server/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o mail-server cmd/server/main.go

# Stage 3: Final image
FROM alpine:latest

# Install ca-certificates for HTTPS
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy backend binary
COPY --from=backend-builder /app/mail-server .

# Copy frontend build
COPY --from=frontend-builder /app/dist ./web/dist

# Create directory for database
RUN mkdir -p /root/data

# Expose ports
EXPOSE 8080 25

# Set environment variables
ENV SMTP_DOMAIN=navorate.com
ENV MAIN_MAIL=main@navorate.com
ENV SERVER_PORT=8080
ENV SMTP_PORT=25
ENV DB_PATH=/root/data/mail.db

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Run the application
CMD ["./mail-server"]
