package database

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

// Connect membuat koneksi ke MySQL database
func Connect(host string, port int, user, password, dbname string) error {
	// Format DSN (Data Source Name)
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true&charset=utf8mb4&loc=Local",
		user, password, host, port, dbname)

	// Buka koneksi
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return fmt.Errorf("error opening database: %v", err)
	}

	// Set connection pool settings
	db.SetMaxOpenConns(25)                 // Maximum open connections
	db.SetMaxIdleConns(5)                  // Maximum idle connections
	db.SetConnMaxLifetime(5 * time.Minute) // Maximum connection lifetime

	// Test koneksi
	if err := db.Ping(); err != nil {
		return fmt.Errorf("error connecting to database: %v", err)
	}

	DB = db
	log.Println("✅ Database connected successfully!")
	return nil
}

// Close menutup koneksi database
func Close() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}

// GetDB mengembalikan instance database
func GetDB() *sql.DB {
	return DB
}

// Ping memeriksa koneksi database
func Ping() error {
	if DB == nil {
		return fmt.Errorf("database not initialized")
	}
	return DB.Ping()
}

// CreateTable adalah helper function untuk membuat tabel
// Contoh penggunaan di repository atau migration
func CreateTable(query string) error {
	if DB == nil {
		return fmt.Errorf("database not initialized")
	}
	
	_, err := DB.Exec(query)
	if err != nil {
		return fmt.Errorf("error creating table: %v", err)
	}
	
	return nil
}
