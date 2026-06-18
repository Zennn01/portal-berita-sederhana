# ilustrasi.md

# Ilustrasi Portal Berita Jangkar

## 1. Gambaran Tampilan

Jangkar adalah portal berita dengan tampilan modern, kalem, dan profesional. Website ini tidak dibuat terlalu ramai, tetapi tetap memiliki struktur seperti portal berita populer.

Arah tampilan:

```txt
minimal
modern
rapi
estetik
nyaman dibaca
tidak terlalu cerah
tidak terlalu gelap
mobile friendly
```

Jangkar harus terasa seperti portal berita, bukan blog pribadi biasa.

---

## 2. Konsep Visual

Konsep visual yang dipakai:

```txt
Deep Sea Minimal
```

Makna konsep:
- warna terinspirasi dari laut
- tampilan stabil seperti jangkar
- kesan terpercaya
- tidak terlalu ramai
- nyaman untuk membaca berita

---

## 3. Warna Website

Palet warna:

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

Pemakaian warna:

- Header memakai `#0F2533`.
- Tombol utama memakai `#183B4E`.
- Aksen tombol dan label memakai `#3D8D7A`.
- Background halaman memakai `#EEF3F2`.
- Card berita memakai `#FFFFFF`.
- Border memakai `#D7E2DF`.
- Teks utama memakai `#111827`.
- Teks keterangan memakai `#6B7280`.

---

## 4. Struktur Halaman Home

Susunan halaman home:

```txt
Top bar
Header / navbar
Hero headline
Sidebar terpopuler
Ringkasan fitur
Kategori cepat
Berita terkini
Tag populer
Slot iklan
Footer
```

Gambaran layout:

```txt
┌────────────────────────────────────────────────────────────┐
│ Top Bar: tanggal + deskripsi singkat                      │
├────────────────────────────────────────────────────────────┤
│ Logo Jangkar       Nasional Daerah Pemerintahan ... Search │
├────────────────────────────────────────────────────────────┤
│                                                            │
│ ┌──────────────────────────────────────┐ ┌──────────────┐ │
│ │ Hero Headline + Background Slider    │ │ Terpopuler   │ │
│ │ Judul besar                          │ │ 1. berita    │ │
│ │ Ringkasan                            │ │ 2. berita    │ │
│ │ Tombol baca                          │ │ 3. berita    │ │
│ └──────────────────────────────────────┘ └──────────────┘ │
│                                                            │
│ [Terkini] [Nasional] [Daerah] [Pemerintahan] [Rakyat]     │
│                                                            │
│ ┌──────────────┐ ┌──────────────┐ ┌────────────────────┐ │
│ │ Card berita  │ │ Card berita  │ │ Tag Populer        │ │
│ └──────────────┘ └──────────────┘ └────────────────────┘ │
│ ┌──────────────┐ ┌──────────────┐ ┌────────────────────┐ │
│ │ Card berita  │ │ Card berita  │ │ Slot Iklan         │ │
│ └──────────────┘ └──────────────┘ └────────────────────┘ │
└────────────────────────────────────────────────────────────┘
```

---

## 5. Header dan Navbar

Header dibuat sticky di bagian atas.

Isi header:
- logo Jangkar
- tagline kecil
- menu kategori
- tombol cari
- tombol masuk admin

Menu utama:

```txt
Nasional
Daerah
Pemerintahan
Rakyat
Pendidikan
Ekonomi
```

Untuk mobile, menu berubah menjadi hamburger menu menggunakan Alpine.js.

---

## 6. Hero Headline

Hero headline adalah bagian utama homepage.

Isi hero:
- label Headline Utama
- kategori berita
- status Live Update jika ada
- waktu publish
- nama redaksi
- judul berita besar
- ringkasan pendek
- tombol Baca Selengkapnya
- tombol Lihat Terkini

Bagian belakang hero menggunakan background slider gambar.

Efek hero:
```txt
gambar berganti otomatis
transisi halus
efek zoom pelan
overlay navy gelap
teks tetap mudah dibaca
```

---

## 7. Berita Terpopuler

Bagian terpopuler berada di sidebar kanan.

Isi:
- nomor urut
- judul berita
- jumlah views atau waktu publish

Fungsi:
- menampilkan berita paling banyak dibaca
- membuat pembaca lanjut membaca artikel lain
- meningkatkan engagement halaman

Urutan populer berdasarkan kolom `views`.

---

## 8. Card Berita

Card berita digunakan untuk daftar berita terkini.

Isi card:
- thumbnail
- kategori
- judul berita
- waktu publish
- ringkasan pendek jika diperlukan

Gaya card:

```txt
background putih
border halus
rounded besar
shadow ringan
hover naik sedikit
judul underline saat hover
```

---

## 9. Kategori Cepat

Kategori cepat dibuat seperti pill button.

Contoh:

```txt
Terkini
Nasional
Daerah
Pemerintahan
Rakyat
Pendidikan
Ekonomi
Teknologi
```

Fungsi:
- memudahkan pembaca pindah kategori
- membuat homepage terasa seperti portal berita sungguhan

---

## 10. Tag Populer

Tag populer berada di sidebar.

Contoh:

```txt
#Bansos
#UMKM
#Pendidikan
#Desa
#Kebijakan
#HargaPokok
```

Fungsi:
- membantu pembaca mencari topik
- menghubungkan berita berdasarkan isu
- membantu SEO

---

## 11. Slot Iklan

Slot iklan digunakan untuk promosi.

Contoh:
- iklan UMKM
- event lokal
- sponsor berita
- promosi kampus
- promosi layanan

Posisi iklan:

```txt
home_top
home_sidebar
article_middle
article_sidebar
```

Untuk awal cukup buat slot iklan di sidebar.

---

## 12. Halaman Detail Berita

Isi halaman detail berita:

```txt
judul berita
kategori
penulis
editor
tanggal publish
gambar utama
isi artikel
tag berita
tombol share
berita terkait
sidebar terpopuler
slot iklan
```

Alur:

```txt
Pembaca klik card berita
↓
Masuk ke /berita/:slug
↓
Sistem mengambil artikel berdasarkan slug
↓
Sistem menambah views
↓
Halaman detail berita ditampilkan
```

---

## 13. Halaman Kategori

Halaman kategori menampilkan berita berdasarkan kanal.

Contoh URL:

```txt
/kategori/pemerintahan
/kategori/daerah
/kategori/pendidikan
```

Isi:
- nama kategori
- deskripsi kategori
- daftar artikel
- load more atau pagination

---

## 14. Halaman Pencarian

Pencarian menggunakan HTMX agar hasil bisa tampil tanpa reload penuh.

Alur:

```txt
User mengetik keyword
↓
HTMX request ke /partial/search?q=
↓
Server mencari artikel
↓
Hasil pencarian tampil di halaman
```

---

## 15. Admin Dashboard

Dashboard admin digunakan untuk mengelola portal.

Isi dashboard:
- total artikel
- artikel published
- artikel draft
- total views
- artikel terbaru
- artikel populer
- tombol tambah berita

Tampilan dashboard:
```txt
clean
card statistik
sidebar admin
tabel rapi
form sederhana
warna tetap Deep Sea Minimal
```

---

## 16. Form Artikel

Field form artikel:

```txt
judul
kategori
tag
ringkasan
isi berita
upload thumbnail
status artikel
headline utama
editor pick
```

Interaksi:
- preview gambar dengan Alpine.js
- simpan draft
- publish artikel
- update status dengan HTMX

---

## 17. Fungsi Untuk Pembaca

Fungsi pembaca:

```txt
membaca berita
mencari berita
melihat berita terbaru
melihat berita populer
melihat berita berdasarkan kategori
melihat berita berdasarkan tag
membagikan berita
```

---

## 18. Fungsi Untuk Admin

Fungsi admin:

```txt
login
mengelola artikel
mengelola kategori
mengelola tag
mengelola headline
mengelola banner
melihat statistik dasar
```

---

## 19. Alur Pembaca

```txt
User membuka website
↓
User melihat headline utama
↓
User melihat berita terbaru atau populer
↓
User memilih artikel
↓
User membaca artikel detail
↓
Sistem menambah views artikel
↓
User bisa membaca berita terkait atau share berita
```

---

## 20. Alur Admin

```txt
Admin membuka /admin/login
↓
Admin login
↓
Admin masuk dashboard
↓
Admin membuat artikel baru
↓
Admin upload gambar
↓
Admin memilih kategori dan tag
↓
Admin menyimpan sebagai draft atau publish
↓
Artikel tampil jika status published
```

---

## 21. Prinsip Tampilan

Hindari:
```txt
warna terlalu cerah
warna terlalu hitam
layout terlalu ramai
font terlalu kecil
ikon berlebihan
animasi berlebihan
```

Utamakan:
```txt
teks mudah dibaca
ruang kosong cukup
warna kalem
gambar berita besar
headline kuat
navigasi jelas
mobile friendly
```
