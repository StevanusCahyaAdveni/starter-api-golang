package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"strconv"
	"time"

	"starterApiGo/helpers"
	"starterApiGo/models"
	"starterApiGo/repositories"

	"github.com/gorilla/mux"
)

// ProductHandler menangani HTTP requests untuk products
type ProductHandler struct {
	repo       repositories.ProductRepository
	uploadDir  string
	allowedExt []string
}

// NewProductHandler membuat instance baru ProductHandler
func NewProductHandler(repo repositories.ProductRepository, uploadDir string, allowedExt []string) *ProductHandler {
	return &ProductHandler{
		repo:       repo,
		uploadDir:  uploadDir,
		allowedExt: allowedExt,
	}
}

// GetAll menangani GET request untuk mengambil semua products
// GET /api/products
func (h *ProductHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	products, err := h.repo.GetAll()
	if err != nil {
		helpers.InternalServerErrorResponse(w, "Failed to get products")
		return
	}
	
	helpers.SuccessResponse(w, products, "Products retrieved successfully")
}

// GetByID menangani GET request untuk mengambil product berdasarkan ID
// GET /api/products/{id}
func (h *ProductHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	// Get ID from URL params
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		helpers.BadRequestResponse(w, "Invalid product ID")
		return
	}
	
	product, err := h.repo.GetByID(id)
	if err != nil {
		if err.Error() == "product not found" {
			helpers.NotFoundResponse(w, "Product not found")
		} else {
			helpers.InternalServerErrorResponse(w, "Failed to get product")
		}
		return
	}
	
	helpers.SuccessResponse(w, product, "Product retrieved successfully")
}

// Create menangani POST request untuk membuat product baru
// POST /api/products
func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	// Parse JSON body
	var input models.ProductInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		helpers.BadRequestResponse(w, "Invalid request body")
		return
	}
	
	// Validate input
	validationErrors := helpers.NewValidationErrors()
	
	if ok, msg := helpers.ValidateRequired(input.Name, "Name"); !ok {
		validationErrors.Add("name", msg)
	}
	
	if ok, msg := helpers.ValidatePositive(input.Price, "Price"); !ok {
		validationErrors.Add("price", msg)
	}
	
	if ok, msg := helpers.ValidateNumeric(float64(input.Stock), "Stock"); !ok {
		validationErrors.Add("stock", msg)
	}
	
	if validationErrors.HasErrors() {
		helpers.ValidationErrorResponse(w, validationErrors)
		return
	}
	
	// Sanitize input
	input.Name = helpers.SanitizeString(input.Name)
	input.Description = helpers.SanitizeString(input.Description)
	
	// Create product
	product := &models.Product{
		Name:        input.Name,
		Description: input.Description,
		Price:       input.Price,
		Stock:       input.Stock,
	}
	
	if err := h.repo.Create(product); err != nil {
		helpers.InternalServerErrorResponse(w, "Failed to create product")
		return
	}
	
	helpers.CreatedResponse(w, product, "Product created successfully")
}

// Update menangani PUT request untuk update product
// PUT /api/products/{id}
func (h *ProductHandler) Update(w http.ResponseWriter, r *http.Request) {
	// Get ID from URL params
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		helpers.BadRequestResponse(w, "Invalid product ID")
		return
	}
	
	// Check if product exists
	existingProduct, err := h.repo.GetByID(id)
	if err != nil {
		if err.Error() == "product not found" {
			helpers.NotFoundResponse(w, "Product not found")
		} else {
			helpers.InternalServerErrorResponse(w, "Failed to get product")
		}
		return
	}
	
	// Parse JSON body
	var input models.ProductInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		helpers.BadRequestResponse(w, "Invalid request body")
		return
	}
	
	// Validate input
	validationErrors := helpers.NewValidationErrors()
	
	if ok, msg := helpers.ValidateRequired(input.Name, "Name"); !ok {
		validationErrors.Add("name", msg)
	}
	
	if ok, msg := helpers.ValidatePositive(input.Price, "Price"); !ok {
		validationErrors.Add("price", msg)
	}
	
	if ok, msg := helpers.ValidateNumeric(float64(input.Stock), "Stock"); !ok {
		validationErrors.Add("stock", msg)
	}
	
	if validationErrors.HasErrors() {
		helpers.ValidationErrorResponse(w, validationErrors)
		return
	}
	
	// Sanitize input
	input.Name = helpers.SanitizeString(input.Name)
	input.Description = helpers.SanitizeString(input.Description)
	
	// Update product
	existingProduct.Name = input.Name
	existingProduct.Description = input.Description
	existingProduct.Price = input.Price
	existingProduct.Stock = input.Stock
	
	if err := h.repo.Update(existingProduct); err != nil {
		helpers.InternalServerErrorResponse(w, "Failed to update product")
		return
	}
	
	helpers.SuccessResponse(w, existingProduct, "Product updated successfully")
}

// Delete menangani DELETE request untuk menghapus product
// DELETE /api/products/{id}
func (h *ProductHandler) Delete(w http.ResponseWriter, r *http.Request) {
	// Get ID from URL params
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		helpers.BadRequestResponse(w, "Invalid product ID")
		return
	}
	
	// Get product untuk mendapatkan image path
	product, err := h.repo.GetByID(id)
	if err != nil {
		if err.Error() == "product not found" {
			helpers.NotFoundResponse(w, "Product not found")
		} else {
			helpers.InternalServerErrorResponse(w, "Failed to get product")
		}
		return
	}
	
	// Delete product dari database
	if err := h.repo.Delete(id); err != nil {
		helpers.InternalServerErrorResponse(w, "Failed to delete product")
		return
	}
	
	// Delete image file jika ada
	if product.ImagePath != "" {
		helpers.DeleteFile(product.ImagePath)
	}
	
	helpers.SimpleSuccessResponse(w, "Product deleted successfully")
}

// Search menangani GET request untuk mencari products
// GET /api/products/search?q=keyword
func (h *ProductHandler) Search(w http.ResponseWriter, r *http.Request) {
	keyword := r.URL.Query().Get("q")
	if keyword == "" {
		helpers.BadRequestResponse(w, "Search keyword is required")
		return
	}
	
	keyword = helpers.SanitizeString(keyword)
	
	products, err := h.repo.Search(keyword)
	if err != nil {
		helpers.InternalServerErrorResponse(w, "Failed to search products")
		return
	}
	
	helpers.SuccessResponse(w, products, "Search completed successfully")
}

// UploadImage menangani POST request untuk upload gambar product
// POST /api/products/{id}/upload
func (h *ProductHandler) UploadImage(w http.ResponseWriter, r *http.Request) {
	// Get ID from URL params
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		helpers.BadRequestResponse(w, "Invalid product ID")
		return
	}
	
	// Get product
	product, err := h.repo.GetByID(id)
	if err != nil {
		if err.Error() == "product not found" {
			helpers.NotFoundResponse(w, "Product not found")
		} else {
			helpers.InternalServerErrorResponse(w, "Failed to get product")
		}
		return
	}
	
	// Parse multipart form (max 10MB)
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		helpers.BadRequestResponse(w, "File too large (max 10MB)")
		return
	}
	
	// Get file from form
	file, header, err := r.FormFile("image")
	if err != nil {
		helpers.BadRequestResponse(w, "Image file is required")
		return
	}
	defer file.Close()
	
	// Validate file type
	if !helpers.ValidateFileExtension(header.Filename, h.allowedExt) {
		helpers.BadRequestResponse(w, "Invalid file type. Allowed: jpg, jpeg, png, gif")
		return
	}
	
	// Upload file
	filePath, err := helpers.UploadFile(file, header, h.uploadDir, h.allowedExt)
	if err != nil {
		helpers.InternalServerErrorResponse(w, fmt.Sprintf("Failed to upload file: %v", err))
		return
	}
	
	// Delete old image jika ada
	if product.ImagePath != "" {
		helpers.DeleteFile(product.ImagePath)
	}
	
	// Update product dengan image path baru
	product.ImagePath = filePath
	if err := h.repo.Update(product); err != nil {
		// Jika gagal update, hapus file yang baru diupload
		helpers.DeleteFile(filePath)
		helpers.InternalServerErrorResponse(w, "Failed to update product")
		return
	}
	
	helpers.SuccessResponse(w, product, "Image uploaded successfully")
}

// CompressAllImages menangani POST request untuk compress semua gambar products
// POST /api/products/compress
func (h *ProductHandler) CompressAllImages(w http.ResponseWriter, r *http.Request) {
	// Get all products
	products, err := h.repo.GetAll()
	if err != nil {
		helpers.InternalServerErrorResponse(w, "Failed to get products")
		return
	}
	
	// Collect all image paths
	var imagePaths []string
	for _, product := range products {
		if product.ImagePath != "" && helpers.FileExists(product.ImagePath) {
			imagePaths = append(imagePaths, product.ImagePath)
		}
	}
	
	if len(imagePaths) == 0 {
		helpers.NotFoundResponse(w, "No images found to compress")
		return
	}
	
	// Create zip filename
	zipDir := filepath.Join(h.uploadDir, "zips")
	zipFilename := fmt.Sprintf("products_%d.zip", time.Now().Unix())
	zipPath := filepath.Join(zipDir, zipFilename)
	
	// Compress files
	if err := helpers.CompressFiles(imagePaths, zipPath); err != nil {
		helpers.InternalServerErrorResponse(w, fmt.Sprintf("Failed to compress files: %v", err))
		return
	}
	
	// Get file size
	fileSize, _ := helpers.GetFileSize(zipPath)
	
	result := map[string]interface{}{
		"zip_path":    zipPath,
		"zip_file":    zipFilename,
		"total_files": len(imagePaths),
		"file_size":   fileSize,
	}
	
	helpers.SuccessResponse(w, result, "Files compressed successfully")
}
