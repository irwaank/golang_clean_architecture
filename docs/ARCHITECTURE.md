# Engineering Guide & Architecture Principles

Dokumen ini adalah panduan teknis (`living document`) untuk seluruh engineer yang berkontribusi di repository ini. Tujuannya adalah menyamakan **Mental Model** antara Programmer PHP/JS dengan gaya **Idiomatic Go**.

---

## I. Core Philosophy

### 1. Clean Architecture (Layered)
Kita memisahkan aplikasi menjadi lapisan-lapisan tegas.
- **Handler:** Menerima HTTP, Validasi JSON, Panggil Service. (Tahu DTO, Tidak tahu Domain).
- **Service:** Business Logic. (Tahu Domain & Repo Interface, Tidak tahu SQL/Database).
- **Repository:** Akses Data. (Tahu SQL/Driver, Implementasi Interface Domain).
- **Domain:** Data Structure Murni & Interface Contract. (Tidak bergantung pada siapapun).

### 2. Composition over Inheritance
Di Go **TIDAK ADA** `class` atau `extends`.
- Jangan mencari `BaseController` atau `BaseModel`.
- Gunakan **Dependency Injection** via Constructor (Factory) untuk memberikan kemampuan pada struct.

### 3. Explicit is Better than Implicit
- Kita menggunakan **Manual Wiring** di `cmd/api/bootstrap.go`.
- Tidak ada "Magic Container" atau "Auto-wiring". Kita merakit `Repo -> Service -> Handler` secara manual agar dependency graph terlihat jelas.

---

## II. Code Organization Rules

### 1. Encapsulation (Private by Default)
- **Struct Service/Handler/Repo** wajib diawali huruf kecil (Private).
  - ✅ `type exampleService struct { ... }`
  - ❌ `type ExampleService struct { ... }`
- Satu-satunya cara membuat instance adalah melalui **Public Constructor**:
  - `func NewExampleService(...) ExampleService`

### 2. Data Transfer Object (DTO) vs Domain
Jangan gunakan Entity Database untuk input JSON user.
- **DTO (`internal/dto`):** Digunakan di Handler. Ada tag `validate`, `json`.
- **Domain (`internal/domain`):** Digunakan di Service & Repository. Struct murni.
- **Flow:** `JSON -> DTO -> (Handler maps to) -> Domain -> Service`.

### 3. Interface Definition
- Interface didefinisikan di tempat ia **DIBUTUHKAN**, bukan di tempat implementasi.
- Karena Service butuh Repository, maka `ExampleRepository` interface ada di `internal/domain` (atau package service), bukan di package repository.

---

## III. Standard Workflow (How to add new feature)

Jika ingin menambah fitur baru (misal: `Product`), ikuti urutan ini:

1.  **Domain:** Buat `internal/domain/product.go`. Definisikan `struct Product` dan `interface ProductRepository`.
2.  **DTO:** Buat `internal/dto/product_dto.go`. Definisikan Request/Response JSON struct.
3.  **Repository:** Buat `internal/repository/product_postgres.go`. Implement interface domain.
4.  **Service:** Buat `internal/service/product_service.go`. Tulis business logic.
5.  **Handler:** Buat `internal/handler/product_handler.go`. Validasi input & mapping.
6.  **Wiring:** Daftarkan semuanya di `cmd/api/bootstrap.go` pada fungsi `initRouter`.

---

## IV. Testing Strategy

Kita menggunakan **Isolated Unit Testing**.
- **Service Test:** Mock Repository. Pastikan logic bisnis benar.
- **Handler Test:** Mock Service. Pastikan HTTP Status Code & JSON Response benar.
- Jangan test koneksi DB di Unit Test.

Gunakan library:
- `github.com/stretchr/testify/mock` untuk mocking.
- `github.com/stretchr/testify/assert` untuk assertion.

---

## V. Deployment & Docker

Kita menggunakan **Multi-Stage Build** di `Dockerfile`.
- **Stage Dev:** Berisi Go Compiler + Air (Hot Reload).
- **Stage Builder:** Compile binary Go menjadi executable kecil.
- **Stage Production:** Image Alpine kosong + Binary. (Sangat kecil & secure).

**PENTING:** Jangan pernah commit file `.env` ke Git. Gunakan Environment Variable saat deploy ke production.