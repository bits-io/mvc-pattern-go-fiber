# 🚀 Go Fiber + GORM + PostgreSQL — Auth API

Boilerplate REST API dengan autentikasi JWT menggunakan **Go Fiber**, **GORM**, dan **PostgreSQL** dengan struktur **MVC / Layered Architecture**.

---

## 📁 Struktur Project

```
mvc-pattern-go/
├── config/
│   └── database.go          # Koneksi PostgreSQL + AutoMigrate
├── controllers/
│   └── auth_controller.go   # Handler HTTP request
├── middleware/
│   └── auth_middleware.go   # JWT Auth middleware
├── models/
│   └── user.go              # GORM model + DTO request/response
├── repositories/
│   └── user_repository.go   # Query database (interface + implementasi)
├── routes/
│   └── routes.go            # Mapping semua route
├── services/
│   └── auth_service.go      # Business logic
├── utils/
│   ├── jwt.go               # Generate & validasi JWT
│   └── response.go          # Helper response JSON
├── .env.example
├── go.mod
└── main.go                  # Entry point + DI manual
```

---

## ⚡ Quick Start

### 1. Clone & Setup

```bash
git clone <repo>
cd mvc-pattern-go
cp .env.example .env
# Edit .env sesuai konfigurasi database kamu
```

### 2. Install Dependencies

```bash
go mod tidy
```

### 3. Buat Database PostgreSQL

```sql
CREATE DATABASE mvc-pattern-go_db;
```
> GORM akan otomatis migrate tabel `users` saat server dijalankan.

### 4. Jalankan Server

```bash
go run main.go
```

---

## 🌐 API Endpoints

| Method | Endpoint           | Auth | Deskripsi            |
|--------|--------------------|------|----------------------|
| GET    | /health            | ❌   | Health check         |
| POST   | /api/auth/register | ❌   | Registrasi user baru |
| POST   | /api/auth/login    | ❌   | Login & dapat token  |
| GET    | /api/auth/me       | ✅   | Get profil user      |
| POST   | /api/auth/refresh  | ❌   | Refresh access token |

---

## 📦 Request & Response

### POST `/api/auth/register`

**Request:**
```json
{
  "name": "Budi Santoso",
  "email": "budi@example.com",
  "password": "password123"
}
```

**Response `201`:**
```json
{
  "status": true,
  "message": "Registration successful",
  "data": {
    "access_token": "eyJhbGci...",
    "refresh_token": "eyJhbGci...",
    "user": {
      "id": 1,
      "name": "Budi Santoso",
      "email": "budi@example.com",
      "created_at": "2024-01-01T00:00:00Z"
    }
  }
}
```

---

### POST `/api/auth/login`

**Request:**
```json
{
  "email": "budi@example.com",
  "password": "password123"
}
```

**Response `200`:**
```json
{
  "status": true,
  "message": "Login successful",
  "data": {
    "access_token": "eyJhbGci...",
    "refresh_token": "eyJhbGci...",
    "user": { ... }
  }
}
```

---

### GET `/api/auth/me`

**Header:**
```
Authorization: Bearer <access_token>
```

**Response `200`:**
```json
{
  "status": true,
  "message": "User profile fetched",
  "data": {
    "id": 1,
    "name": "Budi Santoso",
    "email": "budi@example.com",
    "created_at": "2024-01-01T00:00:00Z"
  }
}
```

---

### POST `/api/auth/refresh`

**Request:**
```json
{
  "refresh_token": "eyJhbGci..."
}
```

**Response `200`:**
```json
{
  "status": true,
  "message": "Token refreshed successfully",
  "data": {
    "access_token": "eyJhbGci...(baru)",
    "refresh_token": "eyJhbGci...(baru)",
    "user": { ... }
  }
}
```

---

## 🏗️ Alur Dependency Injection

```
main.go
  └── DB (config.ConnectDB)
        └── UserRepository (repositories)
              └── AuthService (services)
                    └── AuthController (controllers)
                          └── Routes (routes)
```

---

## 🔐 Keamanan

- Password di-hash dengan **bcrypt**
- Access token expired dalam **24 jam**
- Refresh token expired dalam **7 hari**
- Refresh token disimpan di database (bisa di-revoke)
- Setiap refresh menghasilkan token baru (rotation)

---

## 📦 Dependencies

| Package | Versi | Fungsi |
|---------|-------|--------|
| gofiber/fiber/v2 | v2.52.5 | HTTP Framework |
| gorm.io/gorm | v1.25.10 | ORM |
| gorm.io/driver/postgres | v1.5.9 | Driver PostgreSQL |
| golang-jwt/jwt/v5 | v5.2.1 | JWT |
| golang.org/x/crypto | v0.24.0 | bcrypt |
| joho/godotenv | v1.5.1 | Load .env |