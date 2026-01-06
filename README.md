# Go REST API Starter Project

🚀 **Production-Ready Starter Template untuk REST API dengan Go + MySQL**

Template lengkap dan siap pakai untuk membuat REST API dengan Go. Sudah dilengkapi dengan struktur folder yang rapi, fungsi-fungsi reusable, dan contoh CRUD lengkap.

---

## 📁 Struktur Project

```
starterApiGo/
├── config/
│   └── config.go              # Konfigurasi & environment variables
├── database/
│   └── mysql.go               # Koneksi database MySQL
├── helpers/
│   ├── response.go            # Standardized JSON responses
│   ├── validation.go          # Reusable validation functions
│   └── fileupload.go          # Upload & compress file functions
├── middleware/
│   ├── logger.go              # Request logging middleware
│   ├── cors.go                # CORS middleware
│   └── ratelimiter.go         # Rate limiting middleware (360 req/min)
├── models/
│   └── product.go             # Contoh model Product
├── repositories/
│   └── product_repository.go  # Database operations untuk Product
├── handlers/
│   └── product_handler.go     # HTTP handlers untuk Product
├── routes/
│   └── routes.go              # Centralized routing
├── uploads/                   # Folder untuk uploaded files
├── main.go                    # Entry point
└── go.mod                     # Dependencies
```

---

---

## ✨ Features

- ✅ **CRUD Operations** - Complete Create, Read, Update, Delete
- ✅ **File Upload** - Image upload with validation
- ✅ **File Compression** - ZIP compression functionality
- ✅ **Search & Filter** - Search products by keyword
- ✅ **Input Validation** - Comprehensive validation helpers
- ✅ **CORS Support** - Cross-Origin Resource Sharing enabled
- ✅ **Request Logging** - Automatic request/response logging
- ✅ **Rate Limiting** - 360 requests/minute per IP address
- ✅ **Error Recovery** - Panic recovery middleware
- ✅ **Standardized Responses** - Consistent JSON response format
- ✅ **Clean Architecture** - Maintainable & scalable structure

---

## ⚡ Quick Start

### 1️⃣ Setup Database

Buat database MySQL:

```sql
CREATE DATABASE go_starter;
```

### 2️⃣ Clone & Install

```bash
cd "d:\GO Project\starterApiGo"
go mod tidy
```

### 3️⃣ Konfigurasi Database

Edit file **config/config.go** atau set environment variables:

```bash
# Via environment variables (optional)
export DB_HOST=localhost
export DB_PORT=3306
export DB_USER=root
export DB_PASSWORD=your_password
export DB_NAME=go_starter
export SERVER_PORT=8080
```

Atau langsung edit default values di `config/config.go`:

```go
DBHost:     getEnv("DB_HOST", "localhost"),
DBPort:     getEnvInt("DB_PORT", 3306),
DBUser:     getEnv("DB_USER", "root"),
DBPassword: getEnv("DB_PASSWORD", "password"), // Ganti ini
DBName:     getEnv("DB_NAME", "go_starter"),
```

### 4️⃣ Run Server

```bash
go run main.go
```

Server akan berjalan di: **http://localhost:8080**

**Note:** Semua endpoint dilindungi dengan rate limiting (360 requests/minute per IP).

---

## 📚 API Endpoints

### Products CRUD

| Method   | Endpoint                         | Description         |
| -------- | -------------------------------- | ------------------- |
| `GET`    | `/api/products`                  | Get semua products  |
| `GET`    | `/api/products/{id}`             | Get product by ID   |
| `POST`   | `/api/products`                  | Create product baru |
| `PUT`    | `/api/products/{id}`             | Update product      |
| `DELETE` | `/api/products/{id}`             | Delete product      |
| `GET`    | `/api/products/search?q=keyword` | Search products     |

### File Upload & Compress

| Method | Endpoint                    | Description                |
| ------ | --------------------------- | -------------------------- |
| `POST` | `/api/products/{id}/upload` | Upload image product       |
| `POST` | `/api/products/compress`    | Compress all images to ZIP |

### Health Check

| Method | Endpoint  | Description         |
| ------ | --------- | ------------------- |
| `GET`  | `/health` | Check server status |

---

## 🧪 Contoh Penggunaan API

### 1. Create Product

```bash
curl -X POST http://localhost:8080/api/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Laptop Gaming",
    "description": "Laptop gaming high-end",
    "price": 15000000,
    "stock": 10
  }'
```

**Response:**

```json
{
  "success": true,
  "message": "Product created successfully",
  "data": {
    "id": 1,
    "name": "Laptop Gaming",
    "description": "Laptop gaming high-end",
    "price": 15000000,
    "stock": 10,
    "created_at": "2026-01-06T10:00:00Z",
    "updated_at": "2026-01-06T10:00:00Z"
  }
}
```

### 2. Get All Products

```bash
curl http://localhost:8080/api/products
```

### 3. Get Product by ID

```bash
curl http://localhost:8080/api/products/1
```

### 4. Update Product

```bash
curl -X PUT http://localhost:8080/api/products/1 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Laptop Gaming Pro",
    "description": "Updated description",
    "price": 16000000,
    "stock": 8
  }'
```

### 5. Upload Image

```bash
# Windows PowerShell
curl.exe -X POST http://localhost:8080/api/products/1/upload \
  -F "image=@C:\path\to\image.jpg"

# Linux/Mac
curl -X POST http://localhost:8080/api/products/1/upload \
  -F "image=@/path/to/image.jpg"
```

### 6. Compress All Images

```bash
curl -X POST http://localhost:8080/api/products/compress
```

**Response:**

```json
{
  "success": true,
  "message": "Files compressed successfully",
  "data": {
    "zip_path": "./uploads/zips/products_1704531000.zip",
    "zip_file": "products_1704531000.zip",
    "total_files": 5,
    "file_size": 2048576
  }
}
```

### 7. Search Products

```bash
curl "http://localhost:8080/api/products/search?q=laptop"
```

### 8. Delete Product

```bash
curl -X DELETE http://localhost:8080/api/products/1
```

---

## 🐘 Testing dengan PHP

Sudah disediakan 2 file PHP untuk testing API:

### 1. **test-api.php** - CLI Testing Script

Test semua endpoint API via command line dengan output detail.

**Cara Menggunakan:**

```bash
# Pastikan Go server sudah running
go run main.go

# Di terminal lain, jalankan PHP script
php test-api.php
```

**Fitur:**

- ✅ Otomatis test semua endpoint
- ✅ Create multiple products
- ✅ Test CRUD operations
- ✅ Upload & compress files
- ✅ Health check
- ✅ Response dengan format JSON yang rapi

**Output:**

```
🚀 TESTING GO REST API

========================================
  1. CREATE PRODUCT
========================================
HTTP Code: 201
Response:
{
  "success": true,
  "message": "Product created successfully",
  "data": { ... }
}

✅ Product ID created: 1
...
```

### 2. **test-api-form.php** - Web Interface

Test API dengan tampilan HTML form yang interaktif.

**Cara Menggunakan:**

**Option 1: PHP Built-in Server**

```bash
php -S localhost:8000
```

Buka browser: `http://localhost:8000/test-api-form.php`

**Option 2: XAMPP/Laragon**

```bash
# Copy file ke htdocs
cp test-api-form.php C:/xampp/htdocs/
# Akses: http://localhost/test-api-form.php
```

**Fitur:**

- 🎨 Tampilan HTML yang menarik dengan CSS modern
- 📋 Form Get All Products
- 🔍 Form Get Product by ID
- 🔎 Form Search Products
- ➕ Form Create New Product
- 📊 Display response dengan syntax highlighting
- 💡 HTTP status code dengan color coding

**Screenshot Preview:**

- Gradient background purple
- Card-based layout
- Real-time response display
- HTTP status code badges

### Helper Functions di test-api.php

File `test-api.php` juga menyediakan helper functions yang bisa digunakan:

```php
// Include file
require_once 'test-api.php';

// Gunakan helper functions
$products = getAllProducts();
$product = getProductById(1);
$result = createProduct('Product Name', 'Description', 100000, 10);
$result = updateProduct(1, 'New Name', 'New Desc', 150000, 8);
$result = deleteProduct(1);
$products = searchProducts('laptop');
$result = uploadProductImage(1, './image.jpg');
$result = compressAllImages();
```

### Testing Flow

**Recommended Testing Flow:**

1. **Start Go Server**

   ```bash
   go run main.go
   ```

2. **Test via CLI (Quick Test)**

   ```bash
   php test-api.php
   ```

   Output akan menampilkan semua test results

3. **Test via Browser (Interactive Test)**

   ```bash
   php -S localhost:8000
   ```

   Buka browser dan test manual dengan form

4. **Integration Testing**
   - Gunakan helper functions di PHP untuk integrasi dengan aplikasi
   - Copy-paste helper functions ke project PHP Anda

### Tips Testing dengan PHP

**1. Cek Koneksi API:**

```php
$response = callAPI('GET', 'http://localhost:8080/health');
if ($response['http_code'] == 200) {
    echo "✅ API Server is running!";
} else {
    echo "❌ Cannot connect to API";
}
```

**2. Handle Errors:**

```php
$response = callAPI('GET', API_BASE_URL . '/products');
if ($response['success'] && $response['http_code'] == 200) {
    $products = $response['data']['data'];
    // Process products
} else {
    echo "Error: " . $response['data']['error'];
}
```

**3. Upload File:**

```php
// test-api.php sudah handle upload
// Pastikan file image ada di directory yang sama
if (file_exists('test-image.jpg')) {
    $result = uploadProductImage(1, 'test-image.jpg');
    print_r($result);
}
```

### Requirements PHP Testing

- PHP 7.4 atau lebih tinggi
- Extension PHP: curl, json (biasanya sudah enabled)
- Go server running di port 8080
- Database MySQL sudah ter-setup

---

## 🎯 Cara Membuat Endpoint Baru

### Step 1: Buat Model (models/)

```go
// models/user.go
package models

type User struct {
    ID    int    `json:"id"`
    Name  string `json:"name"`
    Email string `json:"email"`
}

type UserInput struct {
    Name  string `json:"name"`
    Email string `json:"email"`
}
```

### Step 2: Buat Repository (repositories/)

```go
// repositories/user_repository.go
package repositories

import (
    "database/sql"
    "starterApiGo/models"
)

type UserRepository interface {
    Create(user *models.User) error
    GetByID(id int) (*models.User, error)
    // tambahkan method lain...
}

type userRepository struct {
    db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
    return &userRepository{db: db}
}

func (r *userRepository) Create(user *models.User) error {
    query := `INSERT INTO users (name, email) VALUES (?, ?)`
    result, err := r.db.Exec(query, user.Name, user.Email)
    // ... handle error & get last insert id
    return nil
}

// Copy pattern dari product_repository.go untuk method lain
```

### Step 3: Buat Handler (handlers/)

```go
// handlers/user_handler.go
package handlers

import (
    "encoding/json"
    "net/http"
    "starterApiGo/helpers"
    "starterApiGo/models"
    "starterApiGo/repositories"
)

type UserHandler struct {
    repo repositories.UserRepository
}

func NewUserHandler(repo repositories.UserRepository) *UserHandler {
    return &UserHandler{repo: repo}
}

func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
    var input models.UserInput
    if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
        helpers.BadRequestResponse(w, "Invalid request body")
        return
    }

    // Validation
    validationErrors := helpers.NewValidationErrors()
    if ok, msg := helpers.ValidateRequired(input.Name, "Name"); !ok {
        validationErrors.Add("name", msg)
    }
    if !helpers.ValidateEmail(input.Email) {
        validationErrors.Add("email", "Invalid email format")
    }
    if validationErrors.HasErrors() {
        helpers.ValidationErrorResponse(w, validationErrors)
        return
    }

    user := &models.User{
        Name:  input.Name,
        Email: input.Email,
    }

    if err := h.repo.Create(user); err != nil {
        helpers.InternalServerErrorResponse(w, "Failed to create user")
        return
    }

    helpers.CreatedResponse(w, user, "User created successfully")
}

// Copy pattern dari product_handler.go untuk method lain
```

### Step 4: Tambahkan Routes (routes/routes.go)

```go
// Tambahkan di SetupRoutes()
userHandler := handlers.NewUserHandler(userRepo)

api.HandleFunc("/users", userHandler.GetAll).Methods("GET")
api.HandleFunc("/users/{id}", userHandler.GetByID).Methods("GET")
api.HandleFunc("/users", userHandler.Create).Methods("POST")
api.HandleFunc("/users/{id}", userHandler.Update).Methods("PUT")
api.HandleFunc("/users/{id}", userHandler.Delete).Methods("DELETE")
```

### Step 5: Initialize di main.go

```go
// Di main.go, tambahkan:
userRepo := repositories.NewUserRepository(database.GetDB())
userHandler := handlers.NewUserHandler(userRepo)

// Pass ke SetupRoutes
router := routes.SetupRoutes(productHandler, userHandler)
```

---

## 🛠️ Helper Functions yang Tersedia

### Response Helpers (helpers/response.go)

```go
// Success responses
helpers.SuccessResponse(w, data, "Success message")
helpers.CreatedResponse(w, data, "Created message")
helpers.SimpleSuccessResponse(w, "Success message")

// Error responses
helpers.ErrorResponse(w, statusCode, "Error message")
helpers.BadRequestResponse(w, "Bad request")
helpers.NotFoundResponse(w, "Not found")
helpers.InternalServerErrorResponse(w, "Server error")
helpers.ValidationErrorResponse(w, validationErrors)
```

### Validation Helpers (helpers/validation.go)

```go
// Validation functions
helpers.ValidateRequired(value, "FieldName")
helpers.ValidateMinLength(value, 5, "FieldName")
helpers.ValidateMaxLength(value, 100, "FieldName")
helpers.ValidateEmail(email)
helpers.ValidatePhone(phone)
helpers.ValidatePositive(value, "FieldName")
helpers.ValidateFileExtension(filename, allowedExtensions)

// Sanitization
helpers.SanitizeString(input)
helpers.SanitizeFilename(filename)

// Validation errors
validationErrors := helpers.NewValidationErrors()
validationErrors.Add("field", "error message")
if validationErrors.HasErrors() {
    // handle errors
}
```

### File Upload Helpers (helpers/fileupload.go)

```go
// Upload single file
filePath, err := helpers.UploadFile(file, header, uploadDir, allowedTypes)

// Upload multiple files
filePaths, err := helpers.UploadMultipleFiles(files, uploadDir, allowedTypes)

// Delete file
helpers.DeleteFile(filePath)

// Compress files
helpers.CompressFiles(filePaths, outputZipPath)

// Compress directory
helpers.CompressDirectory(sourceDir, outputZipPath)

// Check file exists
helpers.FileExists(filePath)

// Get file size
size, err := helpers.GetFileSize(filePath)
```

---

## 🎨 Response Format

Semua response menggunakan format standard:

### Success Response

```json
{
  "success": true,
  "message": "Operation successful",
  "data": { ... }
}
```

### Error Response

```json
{
  "success": false,
  "error": "Error message"
}
```

### Validation Error Response

```json
{
  "success": false,
  "message": "Validation failed",
  "data": {
    "name": "Name is required",
    "price": "Price must be greater than 0"
  }
}
```

---

## �️ Rate Limiting

Project ini sudah dilengkapi dengan **rate limiting middleware** untuk melindungi API dari abuse dan overload.

### Configuration

- **Limit**: 360 requests per minute per IP
- **Algorithm**: Token Bucket (via `golang.org/x/time/rate`)
- **Tracking**: Per IP address dengan support untuk proxy headers
- **Response**: HTTP 429 (Too Many Requests) ketika limit terlampaui

### How It Works

Rate limiter akan:
1. Track setiap request berdasarkan IP address
2. Allow maksimal 360 requests per minute per IP
3. Return error 429 jika limit terlampaui
4. Auto-cleanup visitor map setiap 5 menit

### Usage

**Already Applied Globally** (semua endpoint terlindungi):
```go
// routes/routes.go
router.Use(middleware.RateLimit)
```

**Custom Rate Limit** untuk endpoint tertentu:
```go
// 100 requests/minute untuk endpoint special
customLimiter := middleware.NewRateLimiter(100)
api.HandleFunc("/special", customLimiter.Middleware(handler)).Methods("GET")
```

**Testing:**
```powershell
# Windows - send 10 rapid requests
1..10 | ForEach-Object { curl.exe http://localhost:8080/api/products }
```

When exceeded:
```json
HTTP/1.1 429 Too Many Requests
Rate limit exceeded. Maximum 360 requests per minute allowed.
```

---

## �🔧 Konfigurasi

Semua konfigurasi ada di **config/config.go**. Bisa menggunakan environment variables atau default values:

| Variable          | Default    | Description          |
| ----------------- | ---------- | -------------------- |
| `SERVER_PORT`     | 8080       | Port server          |
| `DB_HOST`         | localhost  | MySQL host           |
| `DB_PORT`         | 3306       | MySQL port           |
| `DB_USER`         | root       | MySQL user           |
| `DB_PASSWORD`     | password   | MySQL password       |
| `DB_NAME`         | go_starter | Database name        |
| `UPLOAD_DIR`      | ./uploads  | Upload directory     |
| `MAX_UPLOAD_SIZE` | 10485760   | Max file size (10MB) |

---

## 📦 Dependencies

```go
require (
    github.com/go-sql-driver/mysql v1.8.1  // MySQL driver
    github.com/gorilla/mux v1.8.1          // HTTP router
    golang.org/x/time v0.14.0              // Rate limiter
)
```

Install dengan: `go mod tidy`

---

## 🚀 Production Tips

1. **Environment Variables**: Gunakan `.env` file atau system environment
2. **Database Migration**: Buat migration files untuk manage schema
3. **Logging**: Improve logging dengan library seperti `logrus` atau `zap`
4. **Authentication**: Tambahkan JWT middleware untuk protected endpoints
5. **Rate Limiting**: ✅ Already implemented (360 req/min)
6. **Docker**: Buat Dockerfile untuk deployment
7. **Testing**: Tambahkan unit tests dan integration tests
8. **Monitoring**: Add monitoring dengan Prometheus/Grafana
9. **CORS**: Update allowed origins untuk production (lihat middleware/cors.go)

---

## 📝 Notes

- Tabel `products` akan otomatis dibuat saat server start
- File upload disimpan di folder `./uploads/`
- File ZIP disimpan di folder `./uploads/zips/`
- Request dan response di-log otomatis oleh middleware
- CORS sudah diaktifkan untuk semua origins (sesuaikan untuk production)

---

## 🎓 starterApiGo Lebih Lanjut

Struktur project ini menggunakan **Clean Architecture** pattern:

- **Models**: Domain entities
- **Repositories**: Data access layer
- **Handlers**: HTTP handlers (controllers)
- **Helpers**: Reusable functions
- **Middleware**: Request/response interceptors
- **Routes**: API routing configuration

---

## 💡 Tips Penggunaan

1. **Copy-paste friendly**: Semua pattern sudah standardized, tinggal copy untuk endpoint baru
2. **Reusable helpers**: Gunakan helpers yang ada untuk validasi dan response
3. **Easy to extend**: Tambah model, repository, handler, dan route dengan pattern yang sama
4. **Production ready**: Sudah include logging, error handling, dan validation

---

## 🤝 Contributing

Ini adalah starter template, silakan customize sesuai kebutuhan project Anda!

---

**Happy Coding! 🚀**
