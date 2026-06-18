# AGENTS.md

## Status repo
- Repo ini masih berupa spesifikasi awal; belum ada `go.mod`, `package.json`, kode aplikasi, README, atau CI. Sumber instruksi utama saat ini ada di `.agent/project.md`, `.agent/task.md`, dan `.agent/ilustrasi.md`.
- Jangan menganggap command build/test sudah tersedia sebelum membuat manifest yang relevan.

## Target stack dan arsitektur
- Bangun portal berita **Jangkar** dengan Go + Gin, GORM, MySQL/MariaDB, Go Template, Tailwind CSS, Alpine.js, dan HTMX.
- Pola yang diminta: MVC dengan lapisan tambahan `services` dan `repositories`.
- Alur yang diharapkan: Gin router -> controller -> service -> repository -> model/GORM -> MySQL/MariaDB -> template HTML.

## Struktur yang harus diikuti
- Entrypoint Go: `cmd/server/main.go`.
- Koneksi DB: `config/database.go`, load `.env`, gunakan DSN MySQL, dan GORM.
- Domain internal: `internal/models`, `internal/controllers`, `internal/services`, `internal/repositories`, `internal/routes`, `internal/middleware`.
- Template dan aset: `web/templates/{layouts,partials,pages,admin}` dan `web/static/{css,js,images}`.
- Upload artikel disimpan di `uploads/articles`; migration GORM di `migrations/migrate.go`.

## Setup dan command yang terverifikasi dari spesifikasi
- Init Go module yang direncanakan: `go mod init jangkar-news`.
- Dependency Go awal: `github.com/gin-gonic/gin`, `gorm.io/gorm`, `gorm.io/driver/mysql`, `github.com/joho/godotenv`, `golang.org/x/crypto/bcrypt`.
- Dependency CSS awal: `npm install tailwindcss @tailwindcss/cli`.
- Build/watch Tailwind yang diminta: `npx @tailwindcss/cli -i ./web/static/css/input.css -o ./web/static/css/output.css --watch`.
- DB lokal yang ditargetkan: MariaDB/MySQL database `jangkar_news`.
- `.env` yang direncanakan: `APP_NAME=Jangkar`, `APP_PORT=8080`, `DB_HOST=127.0.0.1`, `DB_PORT=3306`, `DB_USER=root`, `DB_PASS=`, `DB_NAME=jangkar_news`.

## Model, status, dan data awal
- AutoMigrate harus mencakup `User`, `Category`, `Article`, `Tag`, `Banner`, dan `Setting`; tabel penghubung artikel-tag bernama `article_tags`.
- Role user: `admin`, `editor`, `writer`; password admin harus di-hash dengan bcrypt.
- Status artikel: `draft`, `review`, `published`, `archived`; artikel publik hanya yang `published`.
- Kategori seed awal: Nasional, Daerah, Pemerintahan, Rakyat, Pendidikan, Ekonomi, Teknologi, Opini.
- Admin awal yang diminta: `Admin Jangkar <admin@jangkar.local>` dengan role `admin`.

## Route penting
- Public: `/`, `/berita/:slug`, `/kategori/:slug`, `/tag/:slug`, `/terkini`, `/terpopuler`, `/search`, `/tentang-kami`, `/redaksi`, `/kontak`.
- Admin: `/admin/login`, `/admin/dashboard`, `/admin/articles`, `/admin/articles/create`, `/admin/articles/:id/edit`, `/admin/categories`, `/admin/tags`, `/admin/banners`, `/admin/settings`.
- HTMX: `GET /partial/search?q=`, `GET /partial/articles/load-more`, `POST /partial/admin/articles/:id/status`, `POST /partial/admin/articles/:id/headline`, `POST /partial/admin/articles/:id/editor-pick`.
- Static route harus melayani `/static` dan `/uploads`.

## UI dan frontend gotcha
- Visual target: “Deep Sea Minimal”; portal berita modern, rapi, kalem, dan mobile friendly, bukan blog pribadi.
- Palet utama: background `#EEF3F2`, card `#FFFFFF`, header `#0F2533`, primary `#183B4E`, accent `#3D8D7A`, accent soft `#DDEFEA`, text `#111827`, secondary `#6B7280`, border `#D7E2DF`.
- Layout utama harus memuat output Tailwind CSS, Alpine.js CDN, HTMX CDN, header, footer, dan slot content.
- Header sticky; menu mobile pakai Alpine.js. Pencarian dan update status artikel memakai HTMX, bukan SPA framework.

## Urutan implementasi aman
- Ikuti urutan `.agent/task.md`: setup Go -> koneksi DB -> model/migration -> routing dasar -> layout frontend -> home/detail/kategori/search -> login admin -> dashboard -> CRUD artikel/kategori/tag -> upload -> headline/populer -> banner/settings -> testing -> README.
- Target awal sebelum fitur lanjutan: server jalan, DB terkoneksi, home tampil, artikel bisa dibuat dari admin, muncul di homepage, dan detail artikel bisa dibuka.

## Verifikasi manual yang diharapkan
- Public: home, detail artikel, kategori, search HTMX, increment views, dan urutan populer berdasarkan `views`.
- Admin: login, tambah/edit/hapus artikel, upload thumbnail, publish/draft, tambah kategori, tambah tag.
- Database: tabel AutoMigrate terbuat, artikel/kategori/tag tersimpan, dan relasi `article_tags` berjalan.
