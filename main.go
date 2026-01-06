package main

import (
	"log"
	"net/http"

	"starterApiGo/config"
	"starterApiGo/database"
	"starterApiGo/handlers"
	"starterApiGo/repositories"
	"starterApiGo/routes"
)

func main() {
	// Load configuration
	cfg := config.GetConfig()

	// Connect to database
	err := database.Connect(
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBName,
	)
	if err != nil {
		log.Fatalf("❌ Database connection failed: %v", err)
	}
	defer database.Close()

	// Create tables
	if err := repositories.CreateProductTable(database.GetDB()); err != nil {
		log.Fatalf("❌ Failed to create tables: %v", err)
	}

	// Initialize repositories
	productRepo := repositories.NewProductRepository(database.GetDB())

	// Initialize handlers
	productHandler := handlers.NewProductHandler(productRepo, cfg.UploadDir, cfg.AllowedTypes)

	// Setup routes
	router := routes.SetupRoutes(productHandler)

	// Start server
	addr := ":" + cfg.ServerPort
	log.Printf("🚀 Server started on http://localhost%s", addr)
	log.Printf("📚 API Documentation: http://localhost%s/api/products", addr)
	log.Printf("❤️  Health Check: http://localhost%s/health", addr)

	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatalf("❌ Server failed to start: %v", err)
	}
}