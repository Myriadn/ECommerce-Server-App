# E-Commerce API - Development Documentation

## Overview

RESTful API untuk E-Commerce Platform menggunakan Golang dengan framework Gin, GORM PostgreSQL, dan Redis.

---

## 1. Tech Stack

| Component      | Technology    |
| -------------- | ------------- |
| Language       | Go 1.25.3     |
| Web Framework  | Gin           |
| ORM            | GORM          |
| Database       | PostgreSQL    |
| Cache/Session  | Redis         |
| Logger         | Zap           |
| Authentication | JWT (planned) |

---

## 2. Project Structure

```
project-app-ecommerce-golang-tim-ubuntu/
├── cmd/                       # Application commands
│   └── server.go             # HTTP server runner
├── internal/                  # Private application code
│   ├── adaptor/              # HTTP handlers (presentation layer)
│   ├── data/                 # Data layer
│   │   ├── entity/           # Database models (21 entities)
│   │   ├── repository/       # Data access layer
│   │   ├── migration.go      # Auto-migration
│   │   └── seeder.go         # Database seeders
│   ├── usecase/              # Business logic layer
│   └── wire/                 # Dependency injection & routing
│       └── wire.go
├── pkg/                       # Public shared packages
│   ├── database/             # Database connections
│   │   ├── postgres.go
│   │   ├── redis.go
│   │   └── database.go
│   ├── middleware/           # HTTP middlewares
│   │   ├── auth.go
│   │   ├── cors.go
│   │   ├── logger.go
│   │   └── recovery.go
│   └── utils/                # Utilities
│       ├── config.go         # Configuration loader
│       ├── logger.go         # Zap logger setup
│       └── response.go       # Standard JSON response
├── logs/                      # Application logs (gitignored)
│   ├── app.log
│   └── error.log
├── .env                       # Environment variables
├── .env.example              # Environment template
└── main.go                   # Application entry point
```

---

## 3. Database Schema (ERD)

### Entities Implemented (21 Tables)

1. **Authentication & Users**
   - `roles` - User roles (Admin, Staff, Customer)
   - `users` - User accounts
   - `sessions` - Active user sessions
   - `password_reset_tokens` - Password reset requests
   - `addresses` - User shipping addresses

2. **Products & Catalog**
   - `categories` - Product categories
   - `products` - Product information
   - `product_variants` - Product variants (size, color, etc)
   - `product_images` - Product image gallery
   - `product_reviews` - Customer reviews & ratings

3. **Inventory**
   - `inventory_logs` - Stock movement tracking

4. **Shopping**
   - `wishlists` - User wishlist
   - `carts` - Shopping cart items

5. **Orders**
   - `orders` - Order information
   - `order_items` - Order line items with snapshot

6. **Marketing**
   - `promotions` - Discount promotions
   - `promotion_products` - Product-specific promotions
   - `banners` - Homepage banners

7. **Audit**
   - `activity_logs` - System activity logging

### Key Features:

- UUID primary keys
- Soft delete for User & Product
- Hard delete for Session & Password Reset Token
- Denormalized fields for performance (total_sold, avg_rating)
- Snapshot pattern for Order Items
- Foreign key constraints

---

## 4. Configuration System

### Environment Variables

```env
# Application
APP_NAME=E-Commerce API
APP_ENV=development
APP_PORT=8080

# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=ecommerce_db

# Redis
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_DB=0
REDIS_SESSION_DB=1

# JWT
JWT_SECRET=your-secret-key
JWT_ACCESS_TOKEN_EXPIRE=15m
JWT_REFRESH_TOKEN_EXPIRE=168h

# CORS
CORS_ALLOWED_ORIGINS=http://localhost:3000
```

---

## 5. Logging System

### Features:

- **Console Output**: Colored logs for development
- **File Output**:
  - `logs/app.log` - All logs (JSON format)
  - `logs/error.log` - Error logs only (JSON format)
- **Log Levels**: Debug, Info, Warn, Error, Fatal
- **Structured Logging**: Using Zap logger

### Example Usage:

```go
utils.Info("User logged in", zap.String("email", user.Email))
utils.Error("Database error", zap.Error(err))
```

---

## 6. Middleware

| Middleware | Purpose                          |
| ---------- | -------------------------------- |
| `Recovery` | Panic recovery                   |
| `Logger`   | HTTP request logging             |
| `CORS`     | Cross-Origin Resource Sharing    |
| `Auth`     | JWT authentication (placeholder) |

---

## 7. API Endpoints

### Health Check

- `GET /health` - Service health status
- `GET /ping` - Simple ping endpoint

### Authentication (Not Implemented)

- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/logout`
- `POST /api/v1/auth/refresh`
- `POST /api/v1/auth/forgot-password`
- `POST /api/v1/auth/reset-password`

### Products (Not Implemented)

- `GET /api/v1/products` - List products
- `GET /api/v1/products/:id` - Product detail
- `POST /api/v1/products` - Create (Admin)
- `PUT /api/v1/products/:id` - Update (Admin)
- `DELETE /api/v1/products/:id` - Delete (Admin)

### Categories (Not Implemented)

- `GET /api/v1/categories`
- `GET /api/v1/categories/:id`

---

## 8. Database Seeding

### Initial Data:

**Roles:**

- Administrator (ADM) - Full access
- Staff (STF) - Limited admin access
- Customer (CUST) - User access

**Users:**

- admin@ecommerce.com / password123
- staff@ecommerce.com / password123

**Categories:**

- Electronics
- Fashion
- Home & Living
- Sports

**Banners:**

- Welcome banner (sample)

---

## 9. Standard JSON Response

### Success Response:

```json
{
  "success": true,
  "message": "Operation successful",
  "data": {...},
  "meta": {...}
}
```

### Error Response:

```json
{
  "success": false,
  "message": "Error message",
  "error": {...}
}
```

---

## 10. Running the Application

### Prerequisites:

- Go 1.25.3+
- PostgreSQL 14+
- Redis 6+

### Setup:

```bash
# Install dependencies
go mod tidy

# Copy environment file
cp .env.example .env

# Edit .env with your database credentials

# Run application
go run main.go
```

### Expected Output:

```
INFO    Starting application    {"name": "E-Commerce API", "env": "development", "port": "8080"}
INFO    PostgreSQL connected successfully
INFO    Redis connected successfully
INFO    All database connections are healthy
INFO    Database auto-migration completed successfully
INFO    Database seeding completed successfully
INFO    Starting HTTP server    {"address": ":8080", "env": "development"}
```

---

## 11. Development Workflow

1. **Migration**: Auto-run on application start
2. **Seeding**: Auto-run in development mode
3. **Logging**: Automatic to console and files
4. **Graceful Shutdown**: Ctrl+C to stop server properly

---

## 12. Next Steps (TODO)

- [ ] Implement Authentication (JWT)
- [ ] Implement User Management
- [ ] Implement Product CRUD
- [ ] Implement Category CRUD
- [ ] Implement Cart functionality
- [ ] Implement Order processing
- [ ] Implement Wishlist
- [ ] Implement Promotions
- [ ] Implement Banner management
- [ ] Implement Dashboard analytics
- [ ] Add unit tests
- [ ] Add API documentation (Swagger)
- [ ] Add rate limiting
- [ ] Add CDN integration for image uploads

---

## 13. Architecture Pattern

**Clean Architecture** dengan layer:

1. **Adaptor** (Presentation) - HTTP handlers
2. **UseCase** (Business Logic) - Domain logic
3. **Repository** (Data Access) - Database operations
4. **Entity** (Domain Models) - Business entities

**Dependency Injection**: Manual wiring di `wire.go`
