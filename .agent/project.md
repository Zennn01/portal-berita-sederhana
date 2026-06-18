# project.md

# Project Portal Berita Jangkar

## 1. Identitas Project

Nama project: **Jangkar**

Jenis project:

```txt
Portal Berita Berbasis Web
```

Tagline sementara:

```txt
Berita yang mengikat fakta
```

Jangkar adalah portal berita modern yang berfokus pada berita rakyat, daerah, pemerintahan, pendidikan, ekonomi, teknologi, dan isu publik. Project ini dibuat agar pembaca bisa mengakses berita dengan cepat, rapi, dan nyaman, sementara admin/redaksi dapat mengelola artikel dengan mudah.

---

## 2. Tujuan Project

Tujuan utama project Jangkar:

```txt
Membuat portal berita modern yang ringan, rapi, dan mudah dikelola.
```

Tujuan detail:

- Menampilkan berita terbaru kepada pembaca.
- Menampilkan berita populer berdasarkan jumlah views.
- Menampilkan headline utama di halaman depan.
- Mengelompokkan berita berdasarkan kategori.
- Menghubungkan berita dengan tag/topik.
- Menyediakan dashboard admin untuk mengelola artikel.
- Menyediakan sistem publish dan draft berita.
- Menyediakan fitur upload gambar artikel.
- Menyediakan slot iklan/banner sederhana.
- Membuat tampilan modern menggunakan Tailwind CSS.

---

## 3. Stack Teknologi

Project ini menggunakan stack:

```txt
Backend      : Golang
Framework    : Gin
Database     : MySQL / MariaDB
ORM          : GORM
Frontend     : Go Template + Tailwind CSS
Interaksi    : Alpine.js + HTMX
Arsitektur   : MVC
```

Penjelasan:

- **Golang** digunakan sebagai bahasa backend.
- **Gin** digunakan sebagai framework web untuk routing dan controller.
- **GORM** digunakan sebagai ORM agar pengelolaan database lebih mudah.
- **MySQL/MariaDB** digunakan sebagai database utama.
- **Go Template** digunakan untuk render halaman HTML langsung dari backend.
- **Tailwind CSS** digunakan untuk membuat tampilan modern dan estetik.
- **Alpine.js** digunakan untuk interaksi kecil seperti dropdown, modal, sidebar, dan preview gambar.
- **HTMX** digunakan untuk fitur dinamis ringan seperti search, load more, dan update status tanpa reload penuh.

---

## 4. Arsitektur Project

Arsitektur yang digunakan adalah:

```txt
MVC atau Model View Controller
```

Namun struktur dibuat sedikit lebih rapi dengan tambahan service dan repository.

Alur sistem:

```txt
Browser
  ↓
Gin Router
  ↓
Controller
  ↓
Service
  ↓
Repository
  ↓
Model + GORM
  ↓
MySQL / MariaDB
  ↓
Template HTML
  ↓
Browser
```

Penjelasan:

- **Model** berisi struktur data dan relasi database.
- **View** berisi file template HTML.
- **Controller** menerima request dan menentukan response.
- **Service** berisi logika sistem.
- **Repository** berisi proses query database.
- **Route** mengatur URL aplikasi.
- **Middleware** mengatur proteksi route, seperti login admin.

---

## 5. Jenis Route

Project ini menggunakan 3 jenis route:

### Public Route

Untuk pembaca:

```txt
GET /                         halaman beranda
GET /berita/:slug             detail berita
GET /kategori/:slug           berita berdasarkan kategori
GET /tag/:slug                berita berdasarkan tag
GET /terkini                  berita terbaru
GET /terpopuler               berita populer
GET /search                   pencarian berita
GET /tentang-kami             halaman tentang
GET /redaksi                  halaman redaksi
GET /kontak                   halaman kontak
```

### Admin Route

Untuk admin/redaksi:

```txt
GET  /admin/login
POST /admin/login
GET  /admin/dashboard
GET  /admin/articles
GET  /admin/articles/create
POST /admin/articles
GET  /admin/articles/:id/edit
POST /admin/articles/:id/update
POST /admin/articles/:id/delete
GET  /admin/categories
GET  /admin/tags
GET  /admin/banners
GET  /admin/settings
```

### HTMX Route

Untuk interaksi dinamis ringan:

```txt
GET  /partial/search?q=
GET  /partial/articles/load-more
POST /partial/admin/articles/:id/status
POST /partial/admin/articles/:id/headline
POST /partial/admin/articles/:id/editor-pick
```

---

## 6. Database

Database menggunakan:

```txt
MySQL / MariaDB
```

Database tidak dibuat manual satu per satu. Struktur database dibuat melalui migration menggunakan GORM.

Konsep migration:

```go
db.AutoMigrate(
    &models.User{},
    &models.Category{},
    &models.Article{},
    &models.Tag{},
    &models.Banner{},
    &models.Setting{},
)
```

Database utama:

```txt
jangkar_news
```

---

## 7. Tabel Database

Tabel utama:

```txt
users
categories
articles
tags
article_tags
banners
settings
```

Tabel opsional:

```txt
article_views
```

---

## 8. Detail Tabel

### users

Untuk menyimpan akun admin, editor, dan penulis.

Field:

```txt
id
name
email
password
role
avatar
is_active
created_at
updated_at
```

Role:

```txt
admin
editor
writer
```

---

### categories

Untuk menyimpan kanal berita.

Field:

```txt
id
name
slug
description
is_active
created_at
updated_at
```

Contoh kategori:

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

---

### articles

Untuk menyimpan berita.

Field:

```txt
id
category_id
author_id
editor_id
title
slug
excerpt
content
thumbnail
status
is_headline
is_editor_pick
views
published_at
created_at
updated_at
```

Status artikel:

```txt
draft
review
published
archived
```

---

### tags

Untuk menyimpan topik berita.

Field:

```txt
id
name
slug
created_at
```

Contoh tag:

```txt
Bansos
UMKM
Desa
Pendidikan
Kebijakan
Harga Pokok
```

---

### article_tags

Tabel penghubung artikel dan tag.

Relasi:

```txt
1 artikel bisa punya banyak tag
1 tag bisa dipakai banyak artikel
```

Field:

```txt
article_id
tag_id
```

---

### banners

Untuk menyimpan iklan atau banner.

Field:

```txt
id
title
image
link
position
is_active
start_date
end_date
created_at
updated_at
```

Posisi banner:

```txt
home_top
home_sidebar
article_middle
article_sidebar
```

---

### settings

Untuk menyimpan pengaturan website.

Field:

```txt
id
setting_key
setting_value
updated_at
```

Contoh data:

```txt
site_name = Jangkar
site_tagline = Berita yang mengikat fakta
site_email = redaksi@jangkar.local
```

---

## 9. Struktur Folder

Struktur folder project:

```txt
jangkar-news/
├── cmd/
│   └── server/
│       └── main.go
│
├── config/
│   └── database.go
│
├── internal/
│   ├── models/
│   │   ├── user.go
│   │   ├── article.go
│   │   ├── category.go
│   │   ├── tag.go
│   │   ├── banner.go
│   │   └── setting.go
│   │
│   ├── controllers/
│   │   ├── home_controller.go
│   │   ├── article_controller.go
│   │   ├── category_controller.go
│   │   ├── search_controller.go
│   │   ├── auth_controller.go
│   │   └── admin_article_controller.go
│   │
│   ├── services/
│   │   ├── article_service.go
│   │   ├── auth_service.go
│   │   └── upload_service.go
│   │
│   ├── repositories/
│   │   ├── article_repository.go
│   │   ├── category_repository.go
│   │   ├── tag_repository.go
│   │   └── user_repository.go
│   │
│   ├── routes/
│   │   └── routes.go
│   │
│   └── middleware/
│       └── auth_middleware.go
│
├── web/
│   ├── templates/
│   │   ├── layouts/
│   │   │   ├── main.html
│   │   │   └── admin.html
│   │   │
│   │   ├── partials/
│   │   │   ├── header.html
│   │   │   ├── footer.html
│   │   │   ├── article_card.html
│   │   │   └── sidebar_popular.html
│   │   │
│   │   ├── pages/
│   │   │   ├── home.html
│   │   │   ├── article_detail.html
│   │   │   ├── category.html
│   │   │   ├── search.html
│   │   │   ├── about.html
│   │   │   ├── redaksi.html
│   │   │   └── contact.html
│   │   │
│   │   └── admin/
│   │       ├── login.html
│   │       ├── dashboard.html
│   │       ├── articles.html
│   │       ├── article_form.html
│   │       ├── categories.html
│   │       ├── tags.html
│   │       ├── banners.html
│   │       └── settings.html
│   │
│   └── static/
│       ├── css/
│       │   ├── input.css
│       │   └── output.css
│       ├── js/
│       │   └── app.js
│       └── images/
│
├── uploads/
│   └── articles/
│
├── migrations/
│   └── migrate.go
│
├── .env
├── go.mod
├── package.json
└── README.md
```

---

## 10. Fitur MVP

Fitur awal yang harus dibuat:

```txt
1. Setup project Golang
2. Koneksi database
3. Migration database
4. Layout utama
5. Halaman home
6. Halaman detail berita
7. Halaman kategori
8. Halaman pencarian
9. Login admin
10. Dashboard admin
11. CRUD artikel
12. CRUD kategori
13. CRUD tag
14. Upload gambar artikel
15. Publish dan draft artikel
16. Berita populer berdasarkan views
17. Headline utama
```

Fitur lanjutan:

```txt
1. Banner iklan
2. Editor pick
3. Halaman redaksi
4. Settings website
5. Statistik views detail
6. Komentar pembaca
7. Newsletter
8. Sitemap SEO
```
