# Go Clean Architecture - Modular Monolith Backend

Project ini adalah backend service yang dibangun menggunakan bahasa **Go** dengan pendekatan **Clean Architecture**. Fokus utama project ini adalah: *Maintainability*, *Testability*, dan *Zero-Magic* (Explicit Dependency Injection).

## 🛠 Tech Stack

- **Language:** Go 1.25+
- **Database:** PostgreSQL 15
- **Driver:** pgx/v5 (via database/sql)
- **Router:** net/http (Standard Library Go 1.25)
- **Validation:** go-playground/validator
- **Decimal:** shopspring/decimal (Financial calculation)
- **Deployment:** Docker & Docker Compose (Multi-stage build)

## 🚀 Getting Started (Zero Local Installation)

Project ini didesain agar bisa berjalan 100% di dalam Docker. Anda tidak perlu menginstall Go atau Postgres di laptop Anda.

### Prerequisites
- Docker & Docker Compose

### Development Mode
Jalankan perintah berikut untuk menyalakan API dan Database dengan fitur **Hot-Reload** (Air):

```bash
docker compose up --build

Server akan berjalan di http://localhost:8080.

Database Migration
Untuk menjalankan migrasi database (create table) di lingkungan Docker:

# Masuk ke container app
docker compose exec app sh

# Di dalam container, jalankan:
migrate -path migrations -database "postgres://$DB_USER:$DB_PASS@$DB_HOST:$DB_PORT/$DB_NAME?sslmode=disable" up

🧪 Testing
Untuk menjalankan Unit Test (Service & Handler layer):

# Via Docker Container
docker compose exec app go test -v ./...

📂 Project Structure
├── cmd/api/            # Entry point & Wiring (main.go, bootstrap.go)
├── internal/
│   ├── domain/         # Entities & Repository Interfaces (Pure logic)
│   ├── dto/            # Request/Response Structs (JSON Contracts)
│   ├── service/        # Business Logic & Use Cases
│   ├── repository/     # Database & External API Implementation
│   └── handler/        # HTTP Handlers (Validation & Response mapping)
├── migrations/         # SQL Migration scripts
├── pkg/                # Shared utilities (Config, Response helper)
└── Dockerfile          # Multi-stage build definition
---
```

### File `docs/ARCHITECTURE.md`
Silakan masuk folder `docs/` lalu baca file `ARCHITECTURE.md`.