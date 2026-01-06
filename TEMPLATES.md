# Copy-Paste Code Templates

## 🎯 Template untuk Membuat Module Baru

### Quick Reference: Middleware

**Rate Limiting (Global - semua endpoint):**
```go
// routes/routes.go
router.Use(middleware.RateLimit) // 360 requests/minute
```

**Rate Limiting (Per Endpoint):**
```go
// routes/routes.go
api.HandleFunc("/special", middleware.RateLimit(handler.Method)).Methods("GET")
```

**Custom Rate Limiter:**
```go
// middleware/custom.go
customLimiter := middleware.NewRateLimiter(100) // 100 requests/minute
api.HandleFunc("/vip", customLimiter.Middleware(handler.Method)).Methods("GET")
```

---

### 1. Model Template

```go
// models/nama_model.go
package models

import "time"

type NamaModel struct {
    ID        int       `json:"id"`
    Name      string    `json:"name"`
    // tambahkan field lain...
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

type NamaModelInput struct {
    Name string `json:"name"`
    // tambahkan field input lain...
}

func (NamaModel) TableName() string {
    return "nama_tabel"
}
```

---

### 2. Repository Template

```go
// repositories/nama_repository.go
package repositories

import (
    "database/sql"
    "fmt"
    "starterApiGo/models"
)

type NamaRepository interface {
    Create(item *models.NamaModel) error
    GetByID(id int) (*models.NamaModel, error)
    GetAll() ([]models.NamaModel, error)
    Update(item *models.NamaModel) error
    Delete(id int) error
}

type namaRepository struct {
    db *sql.DB
}

func NewNamaRepository(db *sql.DB) NamaRepository {
    return &namaRepository{db: db}
}

func (r *namaRepository) Create(item *models.NamaModel) error {
    query := `
        INSERT INTO nama_tabel (name, created_at, updated_at)
        VALUES (?, NOW(), NOW())
    `
    result, err := r.db.Exec(query, item.Name)
    if err != nil {
        return fmt.Errorf("failed to create: %v", err)
    }
    id, _ := result.LastInsertId()
    item.ID = int(id)
    return r.db.QueryRow("SELECT created_at, updated_at FROM nama_tabel WHERE id = ?", id).
        Scan(&item.CreatedAt, &item.UpdatedAt)
}

func (r *namaRepository) GetByID(id int) (*models.NamaModel, error) {
    query := `SELECT id, name, created_at, updated_at FROM nama_tabel WHERE id = ?`
    item := &models.NamaModel{}
    err := r.db.QueryRow(query, id).Scan(&item.ID, &item.Name, &item.CreatedAt, &item.UpdatedAt)
    if err == sql.ErrNoRows {
        return nil, fmt.Errorf("not found")
    }
    return item, err
}

func (r *namaRepository) GetAll() ([]models.NamaModel, error) {
    query := `SELECT id, name, created_at, updated_at FROM nama_tabel ORDER BY created_at DESC`
    rows, err := r.db.Query(query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    items := []models.NamaModel{}
    for rows.Next() {
        var item models.NamaModel
        if err := rows.Scan(&item.ID, &item.Name, &item.CreatedAt, &item.UpdatedAt); err != nil {
            return nil, err
        }
        items = append(items, item)
    }
    return items, nil
}

func (r *namaRepository) Update(item *models.NamaModel) error {
    query := `UPDATE nama_tabel SET name = ?, updated_at = NOW() WHERE id = ?`
    result, err := r.db.Exec(query, item.Name, item.ID)
    if err != nil {
        return err
    }
    if rows, _ := result.RowsAffected(); rows == 0 {
        return fmt.Errorf("not found")
    }
    return r.db.QueryRow("SELECT updated_at FROM nama_tabel WHERE id = ?", item.ID).Scan(&item.UpdatedAt)
}

func (r *namaRepository) Delete(id int) error {
    result, err := r.db.Exec("DELETE FROM nama_tabel WHERE id = ?", id)
    if err != nil {
        return err
    }
    if rows, _ := result.RowsAffected(); rows == 0 {
        return fmt.Errorf("not found")
    }
    return nil
}
```

---

### 3. Handler Template

```go
// handlers/nama_handler.go
package handlers

import (
    "encoding/json"
    "net/http"
    "strconv"
    "starterApiGo/helpers"
    "starterApiGo/models"
    "starterApiGo/repositories"
    "github.com/gorilla/mux"
)

type NamaHandler struct {
    repo repositories.NamaRepository
}

func NewNamaHandler(repo repositories.NamaRepository) *NamaHandler {
    return &NamaHandler{repo: repo}
}

// GET /api/nama
func (h *NamaHandler) GetAll(w http.ResponseWriter, r *http.Request) {
    items, err := h.repo.GetAll()
    if err != nil {
        helpers.InternalServerErrorResponse(w, "Failed to get items")
        return
    }
    helpers.SuccessResponse(w, items, "Items retrieved successfully")
}

// GET /api/nama/{id}
func (h *NamaHandler) GetByID(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    id, err := strconv.Atoi(vars["id"])
    if err != nil {
        helpers.BadRequestResponse(w, "Invalid ID")
        return
    }

    item, err := h.repo.GetByID(id)
    if err != nil {
        if err.Error() == "not found" {
            helpers.NotFoundResponse(w, "Item not found")
        } else {
            helpers.InternalServerErrorResponse(w, "Failed to get item")
        }
        return
    }
    helpers.SuccessResponse(w, item, "Item retrieved successfully")
}

// POST /api/nama
func (h *NamaHandler) Create(w http.ResponseWriter, r *http.Request) {
    var input models.NamaModelInput
    if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
        helpers.BadRequestResponse(w, "Invalid request body")
        return
    }

    // Validation
    validationErrors := helpers.NewValidationErrors()
    if ok, msg := helpers.ValidateRequired(input.Name, "Name"); !ok {
        validationErrors.Add("name", msg)
    }
    if validationErrors.HasErrors() {
        helpers.ValidationErrorResponse(w, validationErrors)
        return
    }

    // Sanitize
    input.Name = helpers.SanitizeString(input.Name)

    item := &models.NamaModel{
        Name: input.Name,
    }

    if err := h.repo.Create(item); err != nil {
        helpers.InternalServerErrorResponse(w, "Failed to create item")
        return
    }

    helpers.CreatedResponse(w, item, "Item created successfully")
}

// PUT /api/nama/{id}
func (h *NamaHandler) Update(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    id, err := strconv.Atoi(vars["id"])
    if err != nil {
        helpers.BadRequestResponse(w, "Invalid ID")
        return
    }

    item, err := h.repo.GetByID(id)
    if err != nil {
        helpers.NotFoundResponse(w, "Item not found")
        return
    }

    var input models.NamaModelInput
    if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
        helpers.BadRequestResponse(w, "Invalid request body")
        return
    }

    // Validation
    validationErrors := helpers.NewValidationErrors()
    if ok, msg := helpers.ValidateRequired(input.Name, "Name"); !ok {
        validationErrors.Add("name", msg)
    }
    if validationErrors.HasErrors() {
        helpers.ValidationErrorResponse(w, validationErrors)
        return
    }

    item.Name = helpers.SanitizeString(input.Name)

    if err := h.repo.Update(item); err != nil {
        helpers.InternalServerErrorResponse(w, "Failed to update item")
        return
    }

    helpers.SuccessResponse(w, item, "Item updated successfully")
}

// DELETE /api/nama/{id}
func (h *NamaHandler) Delete(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    id, err := strconv.Atoi(vars["id"])
    if err != nil {
        helpers.BadRequestResponse(w, "Invalid ID")
        return
    }

    if err := h.repo.Delete(id); err != nil {
        if err.Error() == "not found" {
            helpers.NotFoundResponse(w, "Item not found")
        } else {
            helpers.InternalServerErrorResponse(w, "Failed to delete item")
        }
        return
    }

    helpers.SimpleSuccessResponse(w, "Item deleted successfully")
}
```

---

### 4. Tambahkan Routes

```go
// Di routes/routes.go, tambahkan:

// Di parameter function SetupRoutes
func SetupRoutes(productHandler *handlers.ProductHandler, namaHandler *handlers.NamaHandler) http.Handler {
    // ... existing code

    // Nama routes
    api.HandleFunc("/nama", namaHandler.GetAll).Methods("GET")
    api.HandleFunc("/nama/{id}", namaHandler.GetByID).Methods("GET")
    api.HandleFunc("/nama", namaHandler.Create).Methods("POST")
    api.HandleFunc("/nama/{id}", namaHandler.Update).Methods("PUT")
    api.HandleFunc("/nama/{id}", namaHandler.Delete).Methods("DELETE")

    return router
}
```

---

### 5. Update main.go

```go
// Di main.go, tambahkan:

// Initialize repositories
productRepo := repositories.NewProductRepository(database.GetDB())
namaRepo := repositories.NewNamaRepository(database.GetDB())  // tambahkan ini

// Initialize handlers
productHandler := handlers.NewProductHandler(productRepo, cfg.UploadDir, cfg.AllowedTypes)
namaHandler := handlers.NewNamaHandler(namaRepo)  // tambahkan ini

// Setup routes
router := routes.SetupRoutes(productHandler, namaHandler)  // update parameter
```

---

## 🔥 Quick Examples

### Validasi Form dengan Multiple Fields

```go
validationErrors := helpers.NewValidationErrors()

// Required
if ok, msg := helpers.ValidateRequired(input.Name, "Name"); !ok {
    validationErrors.Add("name", msg)
}

// Email
if !helpers.ValidateEmail(input.Email) {
    validationErrors.Add("email", "Invalid email format")
}

// Min/Max length
if ok, msg := helpers.ValidateMinLength(input.Password, 8, "Password"); !ok {
    validationErrors.Add("password", msg)
}

// Numeric/Positive
if ok, msg := helpers.ValidatePositive(input.Price, "Price"); !ok {
    validationErrors.Add("price", msg)
}

// Phone
if !helpers.ValidatePhone(input.Phone) {
    validationErrors.Add("phone", "Invalid phone number")
}

if validationErrors.HasErrors() {
    helpers.ValidationErrorResponse(w, validationErrors)
    return
}
```

---

### Upload File dengan Validasi

```go
// Parse form
if err := r.ParseMultipartForm(10 << 20); err != nil {
    helpers.BadRequestResponse(w, "File too large")
    return
}

// Get file
file, header, err := r.FormFile("file")
if err != nil {
    helpers.BadRequestResponse(w, "File is required")
    return
}
defer file.Close()

// Validate type
allowedTypes := []string{".jpg", ".jpeg", ".png", ".pdf"}
if !helpers.ValidateFileExtension(header.Filename, allowedTypes) {
    helpers.BadRequestResponse(w, "Invalid file type")
    return
}

// Upload
filePath, err := helpers.UploadFile(file, header, "./uploads", allowedTypes)
if err != nil {
    helpers.InternalServerErrorResponse(w, "Failed to upload file")
    return
}
```

---

### Pagination (Optional Extension)

```go
// Parse query params
page, _ := strconv.Atoi(r.URL.Query().Get("page"))
if page < 1 {
    page = 1
}
perPage := 10
offset := (page - 1) * perPage

// Query dengan LIMIT OFFSET
query := `SELECT * FROM table LIMIT ? OFFSET ?`
rows, err := db.Query(query, perPage, offset)

// Count total
var total int64
db.QueryRow("SELECT COUNT(*) FROM table").Scan(&total)

// Response
pagination := helpers.Pagination{
    CurrentPage: page,
    PerPage:     perPage,
    Total:       total,
    TotalPages:  int((total + int64(perPage) - 1) / int64(perPage)),
}

helpers.PaginatedSuccessResponse(w, items, pagination, "Success")
```

---

### Query dengan WHERE Conditions

```go
// Repository method
func (r *repository) GetFiltered(status string, minPrice float64) ([]models.Item, error) {
    query := `
        SELECT * FROM items
        WHERE status = ? AND price >= ?
        ORDER BY created_at DESC
    `
    rows, err := r.db.Query(query, status, minPrice)
    // ... handle rows
}
```

---

### Transaction Example

```go
// Repository method dengan transaction
func (r *repository) CreateWithRelation(item *models.Item, related *models.Related) error {
    tx, err := r.db.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()

    // Insert item
    result, err := tx.Exec("INSERT INTO items (name) VALUES (?)", item.Name)
    if err != nil {
        return err
    }
    itemID, _ := result.LastInsertId()

    // Insert related
    _, err = tx.Exec("INSERT INTO related (item_id, data) VALUES (?, ?)", itemID, related.Data)
    if err != nil {
        return err
    }

    return tx.Commit()
}
```

---

## 🎓 Cheat Sheet Helper Functions

### Response

```go
helpers.SuccessResponse(w, data, "message")
helpers.CreatedResponse(w, data, "message")
helpers.ErrorResponse(w, statusCode, "message")
helpers.BadRequestResponse(w, "message")
helpers.NotFoundResponse(w, "message")
helpers.InternalServerErrorResponse(w, "message")
helpers.ValidationErrorResponse(w, errors)
```

### Validation

```go
helpers.ValidateRequired(value, "Field")
helpers.ValidateEmail(email)
helpers.ValidatePhone(phone, "ID") // ID, US, etc
helpers.ValidateMinLength(str, 5, "Field")
helpers.ValidateMaxLength(str, 100, "Field")
helpers.SanitizeString(input)
```

### Rate Limiting

```go
// Global (all endpoints) - di routes.go
router.Use(middleware.RateLimit)

// Per route
api.HandleFunc("/endpoint", middleware.RateLimit(handler.Method)).Methods("GET")

// Custom rate limit
customLimiter := middleware.NewRateLimiter(100) // 100 req/min
api.HandleFunc("/special", customLimiter.Middleware(handler.Method)).Methods("GET")
```

### Validation

```go
helpers.ValidateRequired(value, "Field")
helpers.ValidateEmail(email)
helpers.ValidatePhone(phone)
helpers.ValidatePositive(value, "Field")
helpers.ValidateFileExtension(filename, allowedExts)
helpers.SanitizeString(input)
helpers.SanitizeFilename(filename)
```

### File Operations

```go
helpers.UploadFile(file, header, uploadDir, allowedTypes)
helpers.DeleteFile(filePath)
helpers.CompressFiles(filePaths, outputZip)
helpers.FileExists(filePath)
helpers.GetFileSize(filePath)
```
