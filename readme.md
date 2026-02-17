<div align="center">

# E-Commerce Platform API — Tim Ubuntu

![Go](https://img.shields.io/badge/Go-1.25-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Gin](https://img.shields.io/badge/Gin-Framework-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-316192?style=for-the-badge&logo=postgresql&logoColor=white)
![Redis](https://img.shields.io/badge/Redis-DC382D?style=for-the-badge&logo=redis&logoColor=white)
![Cloudinary](https://img.shields.io/badge/Cloudinary-3448C5?style=for-the-badge&logo=cloudinary&logoColor=white)
![GitHub Actions](https://img.shields.io/badge/CI/CD-GitHub_Actions-2088FF?style=for-the-badge&logo=github-actions&logoColor=white)

RESTful API backend untuk platform E-Commerce lengkap dengan Dashboard Admin, dibangun dengan **Golang** menggunakan arsitektur **Clean Architecture**.

[Fitur](#fitur) •
[Tech Stack](#tech-stack) •
[Arsitektur](#arsitektur-project) •
[API Endpoints](#api-endpoints) •
[Setup](#getting-started) •
[Deployment](#deployment) •
[Tim](#contributors)

</div>

---

## Deskripsi

Project ini adalah backend service untuk platform E-Commerce yang mencakup:

- **Customer-facing API** — Registrasi, login, browse produk, cart, checkout, order history
- **Admin Dashboard API** — Manajemen produk, staff, banner, promosi, dan laporan penjualan
- **Role-Based Access Control** — Admin (ADM), Staff (STF), dan Customer (CUST)

---

## Fitur

### Authentication & Authorization

- Register, Login, Logout dengan JWT (Access & Refresh Token)
- Forgot Password & Reset Password via email (SMTP)
- Session management via Redis (blacklist token & active session)
- Role-based middleware: `ADM`, `STF`, `CUST`
- Check email availability

### Home & Catalog

- Banner management (CRUD + active banners)
- Kategori produk dengan icon & sorting
- Produk dengan varian (size, color, SKU)
- Galeri foto produk (multi-image via Cloudinary CDN)
- Produk rekomendasi admin (`is_featured`)
- Label **NEW** untuk produk < 30 hari
- Wishlist (tambah/hapus)
- Search & filter produk

### Cart & Order

- CRUD cart per customer
- Preview checkout (ringkasan harga)
- Buat order dengan alamat pengiriman
- Riwayat order customer
- Admin: Process / Cancel order
- Snapshot harga & nama produk pada order item

### Staff Management

- CRUD admin/staff (admin only untuk delete)
- Sorting & pagination
- Password dikirim via email

### Dashboard Admin

- Ringkasan penjualan harian & bulanan
- Total pendapatan & revenue per bulan
- Produk best-selling
- Order status count & recent orders
- Low stock alert
- Export dashboard ke Excel (.xlsx)

### Promotion & Banner

- CRUD promosi (percentage / fixed amount discount)
- Scope: semua produk atau produk tertentu
- Attach/detach produk ke promosi
- CRUD banner dengan scheduling (start/end date)

---

## Tech Stack

| Layer              | Teknologi                                   |
| ------------------ | ------------------------------------------- |
| **Language**       | Go 1.25                                     |
| **Framework**      | Gin                                         |
| **ORM**            | GORM                                        |
| **Database**       | PostgreSQL                                  |
| **Cache/Session**  | Redis (DB 0: JWT Blacklist, DB 1: Sessions) |
| **Authentication** | JWT (Access + Refresh Token)                |
| **CDN/Upload**     | Cloudinary                                  |
| **Email**          | SMTP (gomail)                               |
| **Logging**        | Zap Logger                                  |
| **Export**         | Excelize (Excel), CSV                       |
| **CI/CD**          | GitHub Actions → VPS (SSH + SCP)            |

---

## Arsitektur Project

Project ini menggunakan **Clean Architecture** dengan dependency injection manual (wire pattern):

```
project-app-ecommerce-golang-tim-ubuntu/
├── .github/workflows/       # CI/CD pipeline (GitHub Actions)
├── cmd/                     # Server entry point
├── doc/                     # Dokumentasi tambahan
├── internal/                # Core business logic (private)
│   ├── adaptor/             # HTTP handlers (controller layer)
│   ├── data/
│   │   ├── entity/          # GORM models / domain entities
│   │   ├── migrations/      # SQL migration files
│   │   └── repository/      # Data access layer
│   ├── dto/                 # Request & Response structures
│   ├── usecase/             # Business logic / service layer
│   └── wire/                # Dependency injection wiring
├── logs/                    # Application log files
├── pkg/                     # Shared/reusable packages (public)
│   ├── database/            # PostgreSQL & Redis connection manager
│   ├── exporter/            # CSV & Excel exporter utilities
│   ├── middleware/           # Auth, CORS, Logger, Recovery
│   └── utils/               # Config, JWT, Hash, Email, Upload, Logger, Response
├── postman/                 # Postman collection files
├── rules/                   # ERD, Figma designs, task specs
├── scripts/                 # Utility scripts (redis-monitor.sh)
├── main.go                  # Application entry point
├── makefile                 # Build & run commands
├── go.mod                   # Go module dependencies
└── go.sum                   # Dependency checksums
```

### Flow Request

```
Client → Gin Router → Middleware (Auth, CORS, Logger)
    → Adaptor (Handler) → UseCase (Business Logic)
    → Repository (Data Access) → Database (PostgreSQL/Redis)
```

---

## Entity Relationship Diagram

<div align="center">
  <img src="rules/erd_fix/image.png" alt="ERD E-Commerce" width="100%"/>
</div>

<details>
<summary>Daftar Entity (22 tabel)</summary>

| Entity               | Deskripsi                               |
| -------------------- | --------------------------------------- |
| `Role`               | Role user (ADM, STF, CUST)              |
| `User`               | Data user dengan soft delete            |
| `Session`            | Active session tracking                 |
| `PasswordResetToken` | Token reset password                    |
| `Address`            | Alamat pengiriman customer              |
| `Category`           | Kategori produk                         |
| `Product`            | Master produk                           |
| `ProductVariant`     | Varian produk (size, color, SKU, stock) |
| `ProductImage`       | Galeri foto produk                      |
| `ProductReview`      | Review & rating produk                  |
| `InventoryLog`       | Log perubahan stok                      |
| `ActivityLog`        | Audit trail aktivitas user              |
| `Wishlist`           | Wishlist customer                       |
| `Cart`               | Keranjang belanja                       |
| `Promotion`          | Data promosi/diskon                     |
| `PromotionProduct`   | Relasi promosi - produk                 |
| `Banner`             | Banner homepage                         |
| `Order`              | Data order                              |
| `OrderItem`          | Item dalam order (with snapshot)        |
| `PaymentMethod`      | Metode pembayaran                       |

</details>

---

## API Endpoints

Base URL: `/api/v1`

### Auth (`/auth`)

| Method | Endpoint                | Deskripsi                  | Auth |
| ------ | ----------------------- | -------------------------- | ---- |
| `POST` | `/auth/register`        | Register user baru         | -    |
| `POST` | `/auth/login`           | Login                      | -    |
| `POST` | `/auth/logout`          | Logout                     | -    |
| `POST` | `/auth/refresh`         | Refresh token              | -    |
| `POST` | `/auth/forgot-password` | Kirim email reset password | -    |
| `POST` | `/auth/reset-password`  | Reset password             | -    |
| `POST` | `/auth/check-email`     | Cek ketersediaan email     | -    |

### Staff (`/staff`)

| Method   | Endpoint     | Deskripsi        | Auth |
| -------- | ------------ | ---------------- | ---- |
| `GET`    | `/staff`     | List semua staff | -    |
| `GET`    | `/staff/:id` | Detail staff     | -    |
| `POST`   | `/staff`     | Tambah staff     | ADM  |
| `PUT`    | `/staff/:id` | Update staff     | ADM  |
| `DELETE` | `/staff/:id` | Hapus staff      | ADM  |

### Category (`/category`)

| Method   | Endpoint        | Deskripsi       | Auth      |
| -------- | --------------- | --------------- | --------- |
| `GET`    | `/category`     | List kategori   | -         |
| `POST`   | `/category`     | Tambah kategori | ADM / STF |
| `PUT`    | `/category/:id` | Update kategori | ADM / STF |
| `DELETE` | `/category/:id` | Hapus kategori  | ADM / STF |

### Product (`/product`)

| Method   | Endpoint       | Deskripsi                | Auth      |
| -------- | -------------- | ------------------------ | --------- |
| `GET`    | `/product`     | List produk (pagination) | -         |
| `GET`    | `/product/:id` | Detail produk            | -         |
| `POST`   | `/product`     | Tambah produk            | ADM / STF |
| `PUT`    | `/product/:id` | Update produk            | ADM / STF |
| `DELETE` | `/product/:id` | Hapus produk             | ADM       |

### Product Variant (`/product/:id/variant`)

| Method   | Endpoint                                 | Deskripsi     | Auth      |
| -------- | ---------------------------------------- | ------------- | --------- |
| `GET`    | `/product/:id/variant`                   | List varian   | ADM / STF |
| `POST`   | `/product/:id/variant`                   | Tambah varian | ADM / STF |
| `DELETE` | `/product/:id/variant/:productVariantId` | Hapus varian  | ADM / STF |

### Product Image (`/product/:id/image`)

| Method   | Endpoint                             | Deskripsi     | Auth      |
| -------- | ------------------------------------ | ------------- | --------- |
| `GET`    | `/product/:id/image`                 | List gambar   | ADM / STF |
| `POST`   | `/product/:id/image`                 | Upload gambar | ADM / STF |
| `DELETE` | `/product/:id/image/:productImageId` | Hapus gambar  | ADM / STF |

### Cart (`/cart/:userId`)

| Method   | Endpoint            | Deskripsi       | Auth |
| -------- | ------------------- | --------------- | ---- |
| `GET`    | `/cart/:userId`     | List cart       | CUST |
| `POST`   | `/cart/:userId`     | Tambah ke cart  | CUST |
| `PUT`    | `/cart/:userId/:id` | Update cart     | CUST |
| `DELETE` | `/cart/:userId/:id` | Hapus dari cart | CUST |

### Order — Admin (`/order`)

| Method | Endpoint             | Deskripsi        | Auth      |
| ------ | -------------------- | ---------------- | --------- |
| `GET`  | `/order`             | List semua order | ADM / STF |
| `GET`  | `/order/:id`         | Detail order     | ADM / STF |
| `PUT`  | `/order/:id/process` | Proses order     | ADM / STF |
| `PUT`  | `/order/:id/cancel`  | Cancel order     | ADM / STF |

### Customer (`/customer/:userId`)

| Method | Endpoint                                  | Deskripsi          | Auth |
| ------ | ----------------------------------------- | ------------------ | ---- |
| `GET`  | `/customer/:userId/addresses`             | List alamat        | CUST |
| `POST` | `/customer/:userId/addresses`             | Tambah alamat      | CUST |
| `PUT`  | `/customer/:userId/addresses/:id/default` | Set default alamat | CUST |
| `GET`  | `/customer/:userId/checkout/preview`      | Preview checkout   | CUST |
| `POST` | `/customer/:userId/checkout`              | Buat order         | CUST |
| `GET`  | `/customer/:userId/orders`                | Riwayat order      | CUST |

### Banner (`/banners`)

| Method   | Endpoint          | Deskripsi         | Auth |
| -------- | ----------------- | ----------------- | ---- |
| `GET`    | `/banners/active` | Banner aktif      | -    |
| `GET`    | `/banners`        | List semua banner | -    |
| `GET`    | `/banners/:id`    | Detail banner     | -    |
| `POST`   | `/banners`        | Tambah banner     | ADM  |
| `PUT`    | `/banners/:id`    | Update banner     | ADM  |
| `DELETE` | `/banners/:id`    | Hapus banner      | ADM  |

### Promotion (`/promotions`)

| Method   | Endpoint                        | Deskripsi      | Auth |
| -------- | ------------------------------- | -------------- | ---- |
| `GET`    | `/promotions/active`            | Promosi aktif  | -    |
| `GET`    | `/promotions/products-discount` | Produk diskon  | -    |
| `GET`    | `/promotions`                   | List promosi   | -    |
| `GET`    | `/promotions/:id`               | Detail promosi | -    |
| `POST`   | `/promotions`                   | Tambah promosi | ADM  |
| `PUT`    | `/promotions/:id`               | Update promosi | ADM  |
| `DELETE` | `/promotions/:id`               | Hapus promosi  | ADM  |
| `POST`   | `/promotions/:id/products`      | Attach produk  | ADM  |
| `DELETE` | `/promotions/:id/products`      | Detach produk  | ADM  |

### Dashboard Admin (`/admin/dashboard`)

| Method | Endpoint                           | Deskripsi           | Auth |
| ------ | ---------------------------------- | ------------------- | ---- |
| `GET`  | `/admin/dashboard/summary`         | Ringkasan dashboard | ADM  |
| `GET`  | `/admin/dashboard/daily-sales`     | Penjualan harian    | ADM  |
| `GET`  | `/admin/dashboard/monthly-sales`   | Penjualan bulanan   | ADM  |
| `GET`  | `/admin/dashboard/revenue`         | Total revenue       | ADM  |
| `GET`  | `/admin/dashboard/best-selling`    | Produk terlaris     | ADM  |
| `GET`  | `/admin/dashboard/monthly-revenue` | Revenue per bulan   | ADM  |
| `GET`  | `/admin/dashboard/order-status`    | Status order count  | ADM  |
| `GET`  | `/admin/dashboard/recent-orders`   | Order terbaru       | ADM  |
| `GET`  | `/admin/dashboard/low-stock`       | Stok menipis        | ADM  |
| `GET`  | `/admin/dashboard/export`          | Export ke Excel     | ADM  |

### Health Check

| Method | Endpoint  | Deskripsi    |
| ------ | --------- | ------------ |
| `GET`  | `/health` | Health check |
| `GET`  | `/ping`   | Ping pong    |

> **Total: 60+ API Endpoints**

---

## Getting Started

### Prerequisites

- **Go** >= 1.25
- **PostgreSQL** >= 14
- **Redis** >= 6
- **Cloudinary** account (untuk upload gambar)

### 1. Clone Repository

```bash
git clone https://github.com/LumosHive/project-app-ecommerce-golang-tim-ubuntu.git
cd project-app-ecommerce-golang-tim-ubuntu
```

### 2. Setup Environment Variables

Buat file `.env` di root project:

```env
# App
APP_NAME=E-Commerce API
APP_ENV=development
APP_PORT=8080
APP_TIMEZONE=Asia/Jakarta
SHUTDOWN_TIMEOUT=10s

# Database (PostgreSQL)
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=ecommerce_db
DB_SSLMODE=disable
DB_MAX_IDLE_CONNS=10
DB_MAX_OPEN_CONNS=100
DB_CONN_MAX_LIFETIME=1h

# Redis
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0
REDIS_SESSION_DB=1

# JWT
JWT_SECRET=your-super-secret-key
JWT_ACCESS_TOKEN_EXPIRE=15m
JWT_REFRESH_TOKEN_EXPIRE=168h

# SMTP (Email)
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USERNAME=your_email@gmail.com
SMTP_PASSWORD=your_app_password
SMTP_FROM_EMAIL=noreply@ecommerce.com
SMTP_FROM_NAME=E-Commerce Platform

# Cloudinary (CDN)
CDN_API_URL=https://api.cloudinary.com/v1_1
CDN_CLOUD_NAME=your_cloud_name
CDN_API_KEY=your_api_key
CDN_API_SECRET=your_api_secret
CDN_UPLOAD_PRESET=your_upload_preset

# CORS
CORS_ALLOWED_ORIGINS=http://localhost:3000,http://localhost:5173
```

### 3. Run Application

```bash
# Install dependencies & run
make sync

# Or just run
make run

# Build for Linux (production)
make build
```

Aplikasi akan berjalan di `http://localhost:8080`

### 4. Auto Migration & Seeder

- **Auto Migration** — Otomatis berjalan saat aplikasi start.
- **Seeder** — Otomatis berjalan hanya di environment `development`, mencakup:
  - Roles (ADM, STF, CUST)
  - Users (Admin, Staff, Customer)
  - Categories, Products, Product Variants
  - Banners, Promotions
  - Payment Methods, Addresses
  - Sample Orders, Carts, Wishlists
  - Inventory Logs, Activity Logs

---

## Deployment

### CI/CD Pipeline — GitHub Actions ke VPS

Project ini menggunakan **GitHub Actions** untuk automated deployment ke VPS.

**Flow:**

```
Push ke branch master → Build binary (Linux/AMD64) → SCP ke VPS → Restart app
```

1. **Trigger** — Push ke branch `master` (hanya file `.go` atau `go.mod`).
2. **Build** — Compile binary `e-commerce-app` untuk `linux/amd64`.
3. **Deploy** — Upload binary ke VPS via SCP.
4. **Restart** — Stop proses lama, start binary baru.

### VPS Setup Requirements

- SSH key sudah dikonfigurasi di **GitHub Secrets**:

| Secret            | Deskripsi                        |
| ----------------- | -------------------------------- |
| `HOST`            | IP address VPS                   |
| `USER`            | Username SSH                     |
| `SSH_PRIVATE_KEY` | Private key untuk authentication |

- PostgreSQL & Redis sudah running di VPS.
- File `.env` sudah ada di `~/app/` di VPS.

### Monitoring Redis di VPS

```bash
bash scripts/redis-monitor.sh
```

Script ini menampilkan:

- JWT blacklist keys (DB 0)
- Active session keys (DB 1)
- Session & blacklist count
- Redis memory usage

---

## Postman Collection

Semua API endpoint tersedia dalam Postman collection di folder `postman/`:

| Collection                                                          | Deskripsi                |
| ------------------------------------------------------------------- | ------------------------ |
| `E-Commerce API - Ubuntu.postman_collection.json`                   | Collection utama         |
| `E-Commerce API - Ubuntu.postman_collection- Auth.json`             | Auth endpoints           |
| `E-Commerce API - Ubuntu.postman_collection- Banner&Promotion.json` | Banner & Promotion       |
| `e commerce (cart).postman_collection.json`                         | Cart endpoints           |
| `e commerce (cart-new).postman_collection.json`                     | Cart endpoints (updated) |
| `e commerce (category).postman_collection.json`                     | Category endpoints       |
| `e commerce (customer).postman_collection.json`                     | Customer endpoints       |
| `e commerce (order management).postman_collection.json`             | Order management         |
| `e commerce (product).postman_collection.json`                      | Product endpoints        |
| `e commerce (product variant).postman_collection.json`              | Product variant          |
| `e commerce (product image).postman_collection.json`                | Product image            |
| `Dashboard_Export.postman_collection.json`                          | Dashboard export         |

---

## License

This project is developed as a final project assignment.

---

<div align="center">

**Built by Tim Ubuntu — LumosHive**

</div>
