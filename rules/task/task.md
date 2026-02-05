# E-Commerce dan Dashboard

Buatlah sebuah aplikasi E-Commerce Platform dan Dashboard, bagian RESTful API untuk backend (menggunakan Golang) dan frontend untuk tampilan website (menggunakan ReactJS). Aplikasi ini dirancang untuk melayani kebutuhan pengguna dalam menjelajahi produk, melakukan pemesanan, melihat riwayat transaksi, serta mengelola sistem e-commerce dari sisi admin/staff.

### Aplikasi terdiri dari dua bagian:

- Frontend (ReactJS): Antarmuka pengguna untuk customer dan admin.
- Backend (Golang): API service yang mengelola seluruh alur data dan autentikasi.

## Fitur-Fitur yang Harus Tersedia

### Authentication (Frontend & Backend)

- Register, Login, Reset Password, Check Email.
- Session dan Token JWT (via Redis).
- Role: Admin & Staff (akses terbatas berdasarkan role).
- Validasi login gagal jika email/password salah.

### Home Page (Frontend)

- Banner (photo, title, subtitle, path).
- Kategori produk.
- Best Selling Product (bulanan).
- Promo mingguan.
- Semua produk (pagination).
- Produk rekomendasi admin.
- Produk baru (< 30 hari diberi label NEW).
- Wishlist (tambah/hapus).
- Jumlah produk di cart.

### Product

- CRUD Produk (admin only untuk delete).
- Detail produk (varian, foto, rating, jumlah rating).
- Produk berdasarkan nama (search).
- Produk berdasarkan kategori (filter).
- Tambah produk ke cart (default quantity = 1).
- Update dan delete isi cart.

### Order & Checkout

- Buat order.
- List cart.
- Alamat pengiriman (CRUD + set default).
- Riwayat order customer.
- Hitung total dan tampilkan rincian order.
- Order hanya bisa dilakukan jika user login.

### Staff Management

- CRUD admin/staff (role = admin only untuk delete).
- Sorting dan pagination list staff.
- Password dikirim via email.

### Dashboard Admin

- Ringkasan penjualan harian dan bulanan.
- Total pendapatan.
- Produk dengan penjualan terbanyak.
- Ringkasan pendapatan per bulan.
- Export data dashboard.

### Banner dan Promotion

- CRUD banner.
- CRUD promotion (diskon produk tertentu).
- Produk diskon menampilkan harga asli, harga diskon, dan nominal diskon.

## Ketentuan Umum

- Dikerjakan dalam tim (Frontend & Backend).
- Backend: Go (Golang), Frontend: ReactJS.
- Desain UI menggunakan Figma (link tersedia di bawah).
- Gunakan API client seperti Postman untuk testing.
- Struktur kode modular dan mudah dibaca.

## Ketentuan Utama

### Untuk Backend (Golang):

- Framework: Gin.
- ORM: GORM, DB: PostgreSQL.
- Redis: Untuk session & JWT.
- Seeder dan automigrate.
- Routing: Gunakan bawaan Gin.
- Validasi input dengan binding + error spesifik.
- Response menggunakan format JSON standar.
- Logging: Gunakan Zap Logger.
- Pagination untuk list endpoint.
- CDN API untuk upload gambar/icon.
- Graceful shutdown.

### Untuk Frontend (ReactJS):

- Gunakan ReactJS (CRA atau Vite).
- Manajemen state: Redux atau Context API.
- Gunakan Axios untuk komunikasi dengan API.
- Protected Route: Autentikasi dan otorisasi berdasarkan role.
- Responsive Design.
- Fitur dashboard admin dan halaman publik user terpisah.
- Implementasi pagination dan filter berdasarkan API backend.
- Validasi form menggunakan Yup/React Hook Form.
- implementasi carousel (custome or use library)

## Ketentuan Tambahan (Nilai Plus)

### Backend:

- Implementasi Goroutine (contoh: notifikasi async, pengiriman email).
- Gunakan prinsip DRY untuk efisiensi kode.
- Buat unit test dengan minimal 50% coverage pada fungsi utama.
- Manajemen promotion terpisah (produk diskon).

### Frontend:

- Gunakan Toast Notification untuk feedback aksi.
- Tambahkan fitur Dark Mode.
- Gunakan Skeleton Loading saat loading data.
- Gunakan Lazy Load untuk gambar produk besar.
- Optimasi dengan code spliting.
- Fetching data with SWR.

## Ketentuan Pengumpulan

- Upload di GitHub masing-masing:
  - Backend: project-app-ecommerce-golang-tim-1
  - Frontend: project-app-ecommerce-frontend-tim-1
- Sertakan:
  - Collection Postman (terstruktur per folder).
  - File database .sql atau migration plan.
  - Video penjelasan project (±10 menit).
  - Instruksi penggunaan (dalam bentuk markdown, PPT, atau Word).
  - Trello board pembagian tugas tim

## Link Figma (Desain)

    Final Project E-Commerce Website (Frontend)
    Dashboard Admin (Backend)
