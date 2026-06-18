# task.md

# Task Pengerjaan Portal Berita Jangkar

Stack final:

```txt
Backend      : Golang + Gin
Database     : MySQL / MariaDB
ORM          : GORM
Frontend     : Go Template + Tailwind CSS
Interaksi    : Alpine.js + HTMX
Arsitektur   : MVC
```

Kerjakan project secara bertahap. Jangan loncat ke fitur besar sebelum fondasi selesai.

---

# 1. Persiapan Environment

## 1.1 Install kebutuhan utama

```bash
sudo pacman -S go mariadb git nodejs npm curl
```

Cek versi:

```bash
go version
mariadb --version
node -v
npm -v
git --version
curl --version
```

## 1.2 Setup MariaDB

```bash
sudo mariadb-install-db --user=mysql --basedir=/usr --datadir=/var/lib/mysql
sudo systemctl enable --now mariadb
sudo systemctl status mariadb
```

Masuk database:

```bash
sudo mariadb
```

Buat database:

```sql
CREATE DATABASE jangkar_news;
SHOW DATABASES;
```

---

# 2. Setup Project Golang

## 2.1 Buat folder project

```bash
mkdir jangkar-news
cd jangkar-news
go mod init jangkar-news
```

## 2.2 Install dependency Go

```bash
go get github.com/gin-gonic/gin
go get gorm.io/gorm
go get gorm.io/driver/mysql
go get github.com/joho/godotenv
go get golang.org/x/crypto/bcrypt
```

## 2.3 Buat file .env

```env
APP_NAME=Jangkar
APP_PORT=8080

DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=root
DB_PASS=
DB_NAME=jangkar_news
```

---

# 3. Struktur Folder

## 3.1 Buat folder utama

```txt
cmd/server
config
internal/models
internal/controllers
internal/services
internal/repositories
internal/routes
internal/middleware
web/templates/layouts
web/templates/partials
web/templates/pages
web/templates/admin
web/static/css
web/static/js
web/static/images
uploads/articles
migrations
```

## 3.2 Buat file awal

```txt
cmd/server/main.go
config/database.go
internal/routes/routes.go
migrations/migrate.go
```

---

# 4. Koneksi Database

## 4.1 Buat koneksi database

File:

```txt
config/database.go
```

Isi yang harus ada:
- load `.env`
- buat DSN MySQL
- konek ke database pakai GORM
- tampilkan pesan jika koneksi berhasil
- handle error jika koneksi gagal

## 4.2 Test koneksi database

Target output:

```txt
Database connected successfully
```

---

# 5. Model dan Migration

## 5.1 Buat model User

File:

```txt
internal/models/user.go
```

Field:
```txt
ID
Name
Email
Password
Role
Avatar
IsActive
CreatedAt
UpdatedAt
```

## 5.2 Buat model Category

File:

```txt
internal/models/category.go
```

Field:
```txt
ID
Name
Slug
Description
IsActive
CreatedAt
UpdatedAt
```

## 5.3 Buat model Article

File:

```txt
internal/models/article.go
```

Field:
```txt
ID
CategoryID
AuthorID
EditorID
Title
Slug
Excerpt
Content
Thumbnail
Status
IsHeadline
IsEditorPick
Views
PublishedAt
CreatedAt
UpdatedAt
```

Status:
```txt
draft
review
published
archived
```

## 5.4 Buat model Tag

File:

```txt
internal/models/tag.go
```

Field:
```txt
ID
Name
Slug
CreatedAt
```

## 5.5 Buat relasi Article dan Tag

Relasi:

```txt
Article many-to-many Tag
```

Tabel penghubung:

```txt
article_tags
```

## 5.6 Buat model Banner

File:

```txt
internal/models/banner.go
```

Field:
```txt
ID
Title
Image
Link
Position
IsActive
StartDate
EndDate
CreatedAt
UpdatedAt
```

## 5.7 Buat model Setting

File:

```txt
internal/models/setting.go
```

Field:
```txt
ID
SettingKey
SettingValue
UpdatedAt
```

## 5.8 Buat migration

File:

```txt
migrations/migrate.go
```

Target:
```txt
Semua tabel berhasil dibuat otomatis lewat GORM AutoMigrate
```

---

# 6. Routing Dasar

## 6.1 Route public

```txt
GET /
GET /berita/:slug
GET /kategori/:slug
GET /tag/:slug
GET /terkini
GET /terpopuler
GET /search
GET /tentang-kami
GET /redaksi
GET /kontak
```

## 6.2 Route admin

```txt
GET  /admin/login
POST /admin/login
GET  /admin/dashboard
```

## 6.3 Static route

Pastikan folder ini bisa diakses:

```txt
/static
/uploads
```

---

# 7. Layout Frontend

## 7.1 Setup Tailwind CSS

```bash
npm install tailwindcss @tailwindcss/cli
```

Buat file:

```txt
web/static/css/input.css
web/static/css/output.css
```

Build Tailwind:

```bash
npx @tailwindcss/cli -i ./web/static/css/input.css -o ./web/static/css/output.css --watch
```

## 7.2 Buat layout utama

File:

```txt
web/templates/layouts/main.html
```

Isi:
- struktur HTML
- link output.css
- Alpine.js CDN
- HTMX CDN
- tempat render content

## 7.3 Buat header

File:

```txt
web/templates/partials/header.html
```

Isi:
- logo Jangkar
- navbar kategori
- tombol search
- tombol masuk admin
- menu mobile

## 7.4 Buat footer

File:

```txt
web/templates/partials/footer.html
```

Isi:
- logo
- deskripsi
- kanal
- redaksi
- kontak
- copyright

---

# 8. Halaman Home

## 8.1 Buat Home Controller

File:

```txt
internal/controllers/home_controller.go
```

Tugas:
- ambil headline
- ambil berita terbaru
- ambil berita populer
- ambil kategori
- ambil tag populer
- render home.html

## 8.2 Buat template home

File:

```txt
web/templates/pages/home.html
```

Bagian home:
- hero headline
- background slider
- sidebar terpopuler
- kategori cepat
- berita terkini
- tag populer
- slot iklan

## 8.3 Buat partial article card

File:

```txt
web/templates/partials/article_card.html
```

Isi:
- thumbnail
- kategori
- judul
- waktu publish
- link detail berita

---

# 9. Halaman Detail Berita

## 9.1 Buat Article Controller

File:

```txt
internal/controllers/article_controller.go
```

Tugas:
- ambil slug
- cari artikel published berdasarkan slug
- tambah views
- ambil berita terkait
- render detail

## 9.2 Buat template detail

File:

```txt
web/templates/pages/article_detail.html
```

Isi:
- judul
- kategori
- penulis
- tanggal
- thumbnail
- isi artikel
- tag
- share button
- berita terkait
- sidebar populer

---

# 10. Halaman Kategori

## 10.1 Buat Category Controller

File:

```txt
internal/controllers/category_controller.go
```

Tugas:
- ambil slug kategori
- cari kategori
- ambil artikel berdasarkan kategori
- render category.html

## 10.2 Buat template kategori

File:

```txt
web/templates/pages/category.html
```

Isi:
- nama kategori
- deskripsi
- daftar artikel
- load more atau pagination

---

# 11. Halaman Search

## 11.1 Buat Search Controller

File:

```txt
internal/controllers/search_controller.go
```

Tugas:
- ambil query
- cari artikel berdasarkan title, excerpt, content
- render search.html

## 11.2 Buat HTMX search

Route:

```txt
GET /partial/search?q=
```

Fungsi:
- hasil pencarian tampil tanpa reload penuh

---

# 12. Halaman About, Redaksi, Kontak

## 12.1 About

File:

```txt
web/templates/pages/about.html
```

Isi:
- penjelasan Jangkar
- visi sederhana
- fokus berita
- nilai redaksi

## 12.2 Redaksi

File:

```txt
web/templates/pages/redaksi.html
```

Isi:
- daftar redaksi
- alamat
- email
- pedoman media

## 12.3 Kontak

File:

```txt
web/templates/pages/contact.html
```

Isi:
- form kontak
- email
- sosial media
- kerja sama iklan

---

# 13. Auth Admin

## 13.1 Halaman login

File:

```txt
web/templates/admin/login.html
```

Isi:
- email
- password
- tombol login
- show/hide password dengan Alpine.js

## 13.2 Auth service

File:

```txt
internal/services/auth_service.go
```

Fungsi:
- cek email
- cek password bcrypt
- buat session login

## 13.3 Auth middleware

File:

```txt
internal/middleware/auth_middleware.go
```

Fungsi:
- cek admin sudah login atau belum
- redirect ke login jika belum login

---

# 14. Dashboard Admin

## 14.1 Layout admin

File:

```txt
web/templates/layouts/admin.html
```

Isi:
- sidebar admin
- topbar
- area content
- logout

## 14.2 Dashboard

File:

```txt
web/templates/admin/dashboard.html
```

Isi:
- jumlah artikel
- jumlah draft
- jumlah published
- total views
- artikel terbaru
- artikel populer

---

# 15. CRUD Artikel

## 15.1 Daftar artikel

File:

```txt
web/templates/admin/articles.html
```

Isi:
- tabel artikel
- filter status
- filter kategori
- tombol tambah
- tombol edit
- tombol hapus
- tombol publish/draft

## 15.2 Form artikel

File:

```txt
web/templates/admin/article_form.html
```

Field:
```txt
judul
kategori
tag
excerpt
content
thumbnail
status
headline
editor pick
```

## 15.3 Upload gambar

Fungsi:
- upload thumbnail
- simpan ke uploads/articles
- simpan path ke database
- preview gambar dengan Alpine.js

## 15.4 Create artikel

Fungsi:
- validasi input
- generate slug
- simpan artikel
- simpan relasi tag

## 15.5 Edit artikel

Fungsi:
- ambil artikel berdasarkan ID
- tampilkan data di form
- update artikel
- update tag
- update thumbnail jika diganti

## 15.6 Delete artikel

Fungsi:
- hapus artikel
- hapus relasi tag
- redirect ke daftar artikel

## 15.7 Publish/draft dengan HTMX

Route:

```txt
POST /partial/admin/articles/:id/status
```

Fungsi:
- ubah status artikel tanpa reload penuh

---

# 16. CRUD Kategori

## 16.1 Halaman kategori admin

File:

```txt
web/templates/admin/categories.html
```

Isi:
- daftar kategori
- form tambah
- edit
- hapus

## 16.2 Fitur kategori

Fungsi:
- tambah kategori
- update kategori
- hapus kategori
- generate slug

---

# 17. CRUD Tag

## 17.1 Halaman tag admin

File:

```txt
web/templates/admin/tags.html
```

Isi:
- daftar tag
- form tambah
- edit
- hapus

## 17.2 Fitur tag

Fungsi:
- tambah tag
- update tag
- hapus tag
- generate slug

---

# 18. Headline dan Editor Pick

## 18.1 Headline

Fungsi:
- admin memilih artikel sebagai headline
- headline tampil di hero homepage
- hanya artikel published yang bisa jadi headline

## 18.2 Editor Pick

Fungsi:
- admin/editor menandai artikel sebagai pilihan editor
- tampil di bagian khusus

---

# 19. Banner / Iklan

## 19.1 Halaman banner admin

File:

```txt
web/templates/admin/banners.html
```

Isi:
- daftar banner
- form tambah
- upload gambar
- posisi banner
- status aktif

## 19.2 Tampilkan banner

Posisi:
```txt
home_sidebar
article_middle
article_sidebar
```

---

# 20. Settings Website

## 20.1 Halaman settings

File:

```txt
web/templates/admin/settings.html
```

Isi:
- nama website
- tagline
- email
- sosial media
- logo

## 20.2 Gunakan settings

Fungsi:
- nama website tampil dari database
- tagline tampil dari database
- email redaksi tampil dari database

---

# 21. Finishing UI

## 21.1 Terapkan warna

Gunakan palet:

```txt
Background utama  : #EEF3F2
Card              : #FFFFFF
Header            : #0F2533
Primary           : #183B4E
Accent            : #3D8D7A
Accent soft       : #DDEFEA
Text utama        : #111827
Text secondary    : #6B7280
Border            : #D7E2DF
```

## 21.2 Responsive mobile

Pastikan rapi di:
- home
- detail berita
- kategori
- search
- login admin
- dashboard admin

## 21.3 Empty state

Buat tampilan jika:
- belum ada berita
- pencarian kosong
- kategori kosong
- tag kosong

---

# 22. Testing

## 22.1 Test public

Cek:
- home tampil
- detail tampil
- kategori tampil
- search berjalan
- views bertambah
- populer berubah

## 22.2 Test admin

Cek:
- login
- tambah artikel
- edit artikel
- hapus artikel
- upload gambar
- publish/draft
- tambah kategori
- tambah tag

## 22.3 Test database

Cek:
- tabel terbuat
- data artikel masuk
- data kategori masuk
- data tag masuk
- relasi article_tags berjalan

---

# 23. Data Dummy

## 23.1 Seed kategori

Kategori awal:

```txt
Nasional
Daerah
Pemerintahan
Rakyat
Pendidikan
Ekonomi
Teknologi
Opini
```

## 23.2 Seed admin

Admin awal:

```txt
Name  : Admin Jangkar
Email : admin@jangkar.local
Role  : admin
```

Password harus di-hash dengan bcrypt.

## 23.3 Artikel dummy

Buat artikel dummy untuk:
- headline
- terkini
- populer
- kategori
- tag
- detail berita

---

# 24. README

Isi README:
- nama project
- stack
- cara install
- cara setup database
- cara migration
- cara menjalankan server
- struktur folder

---

# 25. Urutan Pengerjaan Aman

Urutan paling aman:

```txt
1. Setup environment
2. Setup project Go
3. Koneksi database
4. Model dan migration
5. Routing dasar
6. Layout frontend
7. Home page
8. Detail berita
9. Kategori
10. Search
11. Login admin
12. Dashboard admin
13. CRUD artikel
14. CRUD kategori
15. CRUD tag
16. Upload gambar
17. Headline
18. Berita populer
19. Banner
20. Settings
21. Testing
22. README
```

Target awal:

```txt
Website bisa jalan
Home tampil
Database terkoneksi
Artikel bisa dibuat dari admin
Artikel tampil di homepage
Artikel bisa dibuka detailnya
```
