# --------------------------------------------------------
# 1. BASE STAGE
# Berisi Go SDK dan dependencies. Cache di sini.
# --------------------------------------------------------
FROM golang:1.25-alpine AS base

# Install system dependencies yang dibutuhkan untuk build
# git: untuk fetch dependency
# tzdata: untuk setting timezone
RUN apk add --no-cache git tzdata

WORKDIR /app

# Copy go.mod & go.sum dulu (untuk memanfaatkan Docker Layer Caching)
# Jika file go.mod tidak berubah, docker tidak akan download ulang dependency.
COPY go.mod go.sum ./
RUN go mod download

# --------------------------------------------------------
# 2. DEVELOPMENT STAGE
# Stage ini yang akan dijalankan saat "docker-compose up" di local.
# Ada tool "Air" untuk hot-reload.
# --------------------------------------------------------
FROM base AS dev

# Install Air (Hot Reload Tool)
# Versi terbaru air binary
RUN go install github.com/air-verse/air@latest

# Copy seluruh source code ke dalam container
COPY . .

# Command default adalah menjalankan Air
CMD ["air", "-c", ".air.toml"]

# --------------------------------------------------------
# 3. BUILDER STAGE
# Stage perantara untuk compile binary production.
# --------------------------------------------------------
FROM base AS builder

COPY . .

# Build Binary:
# -ldflags="-s -w": Menghapus debug info (memperkecil ukuran binary)
# -o main: Output nama file
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o main ./cmd/api

# --------------------------------------------------------
# 4. PRODUCTION STAGE (The Gold & Solid Image)
# Kita pakai image 'alpine' kosong. Tanpa Go, tanpa Source Code.
# --------------------------------------------------------
FROM alpine:latest AS production

# Install sertifikat SSL (penting untuk HTTPS request) & Timezone
RUN apk --no-cache add ca-certificates tzdata

WORKDIR /root/

# Copy hanya file BINARY dari stage builder
COPY --from=builder /app/main .
# Copy file .env (Opsional, di production sebaiknya inject via ENV VARS docker)
COPY --from=builder /app/.env . 
# Copy folder migrations jika Anda menjalankannya via CLI binary (opsional)
COPY --from=builder /app/migrations ./migrations

# Expose port
EXPOSE 8080

# Jalankan Binary
CMD ["./main"]