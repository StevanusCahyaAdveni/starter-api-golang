package repositories

import (
	"database/sql"
	"fmt"

	"starterApiGo/models"
)

// ProductRepository interface untuk operasi database product
type ProductRepository interface {
	Create(product *models.Product) error
	GetByID(id int) (*models.Product, error)
	GetAll() ([]models.Product, error)
	Update(product *models.Product) error
	Delete(id int) error
	Search(keyword string) ([]models.Product, error)
}

// productRepository adalah implementasi ProductRepository
type productRepository struct {
	db *sql.DB
}

// NewProductRepository membuat instance baru ProductRepository
func NewProductRepository(db *sql.DB) ProductRepository {
	return &productRepository{db: db}
}

// Create menambahkan product baru ke database
func (r *productRepository) Create(product *models.Product) error {
	query := `
		INSERT INTO products (name, description, price, stock, image_path, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, NOW(), NOW())
	`
	
	result, err := r.db.Exec(query, product.Name, product.Description, product.Price, product.Stock, product.ImagePath)
	if err != nil {
		return fmt.Errorf("failed to create product: %v", err)
	}
	
	// Get last insert ID
	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %v", err)
	}
	
	product.ID = int(id)
	
	// Get created product to fill timestamps
	return r.db.QueryRow("SELECT created_at, updated_at FROM products WHERE id = ?", id).
		Scan(&product.CreatedAt, &product.UpdatedAt)
}

// GetByID mengambil product berdasarkan ID
func (r *productRepository) GetByID(id int) (*models.Product, error) {
	query := `
		SELECT id, name, description, price, stock, image_path, created_at, updated_at
		FROM products
		WHERE id = ?
	`
	
	product := &models.Product{}
	err := r.db.QueryRow(query, id).Scan(
		&product.ID,
		&product.Name,
		&product.Description,
		&product.Price,
		&product.Stock,
		&product.ImagePath,
		&product.CreatedAt,
		&product.UpdatedAt,
	)
	
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("product not found")
	}
	
	if err != nil {
		return nil, fmt.Errorf("failed to get product: %v", err)
	}
	
	return product, nil
}

// GetAll mengambil semua products
func (r *productRepository) GetAll() ([]models.Product, error) {
	query := `
		SELECT id, name, description, price, stock, image_path, created_at, updated_at
		FROM products
		ORDER BY created_at DESC
	`
	
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to get products: %v", err)
	}
	defer rows.Close()
	
	products := []models.Product{}
	for rows.Next() {
		var product models.Product
		err := rows.Scan(
			&product.ID,
			&product.Name,
			&product.Description,
			&product.Price,
			&product.Stock,
			&product.ImagePath,
			&product.CreatedAt,
			&product.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan product: %v", err)
		}
		products = append(products, product)
	}
	
	return products, nil
}

// Update memperbarui product
func (r *productRepository) Update(product *models.Product) error {
	query := `
		UPDATE products
		SET name = ?, description = ?, price = ?, stock = ?, image_path = ?, updated_at = NOW()
		WHERE id = ?
	`
	
	result, err := r.db.Exec(query,
		product.Name,
		product.Description,
		product.Price,
		product.Stock,
		product.ImagePath,
		product.ID,
	)
	
	if err != nil {
		return fmt.Errorf("failed to update product: %v", err)
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %v", err)
	}
	
	if rowsAffected == 0 {
		return fmt.Errorf("product not found")
	}
	
	// Get updated timestamp
	return r.db.QueryRow("SELECT updated_at FROM products WHERE id = ?", product.ID).
		Scan(&product.UpdatedAt)
}

// Delete menghapus product
func (r *productRepository) Delete(id int) error {
	query := `DELETE FROM products WHERE id = ?`
	
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete product: %v", err)
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %v", err)
	}
	
	if rowsAffected == 0 {
		return fmt.Errorf("product not found")
	}
	
	return nil
}

// Search mencari products berdasarkan keyword
func (r *productRepository) Search(keyword string) ([]models.Product, error) {
	query := `
		SELECT id, name, description, price, stock, image_path, created_at, updated_at
		FROM products
		WHERE name LIKE ? OR description LIKE ?
		ORDER BY created_at DESC
	`
	
	searchPattern := "%" + keyword + "%"
	rows, err := r.db.Query(query, searchPattern, searchPattern)
	if err != nil {
		return nil, fmt.Errorf("failed to search products: %v", err)
	}
	defer rows.Close()
	
	products := []models.Product{}
	for rows.Next() {
		var product models.Product
		err := rows.Scan(
			&product.ID,
			&product.Name,
			&product.Description,
			&product.Price,
			&product.Stock,
			&product.ImagePath,
			&product.CreatedAt,
			&product.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan product: %v", err)
		}
		products = append(products, product)
	}
	
	return products, nil
}

// CreateTable membuat tabel products jika belum ada
func CreateProductTable(db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS products (
		id INT AUTO_INCREMENT PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		description TEXT,
		price DECIMAL(10, 2) NOT NULL,
		stock INT NOT NULL DEFAULT 0,
		image_path VARCHAR(500),
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
	`
	
	_, err := db.Exec(query)
	if err != nil {
		return fmt.Errorf("failed to create products table: %v", err)
	}
	
	return nil
}
