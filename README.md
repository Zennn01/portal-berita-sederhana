# Jangkar

Portal berita berbasis Go + Gin, GORM, MySQL/MariaDB, Go Template, Tailwind CSS, Alpine.js, dan HTMX.

## Setup

1. Buat database MariaDB/MySQL `portalberita`.
2. Salin `.env.example` ke `.env` dan isi kredensial DB.
3. Install dependency Go: `go mod download`.
4. Jalankan migration: `go run ./migrations`.
5. Jalankan server: `go run ./cmd/server`.

## Admin awal

- Email: `admin@jangkar.local`
- Password mengikuti `ADMIN_PASSWORD`; fallback development saat ini mengikuti `.env` lokal.

## Command

- Test/compile: `go test ./...`
- Migration: `go run ./migrations`
- Server: `go run ./cmd/server`
- Tailwind build: `npm run tailwind:build`

## Struktur utama

- `cmd/server/main.go` entrypoint server.
- `config/database.go` koneksi database.
- `internal/{models,controllers,services,repositories,routes,middleware}` domain aplikasi.
- `web/templates` template HTML.
- `web/static` aset CSS/JS/images.
- `uploads/articles` upload thumbnail artikel.
