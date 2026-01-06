package routes

import (
	"net/http"

	"starterApiGo/handlers"
	"starterApiGo/middleware"

	"github.com/gorilla/mux"
)

// SetupRoutes mengatur semua routes untuk aplikasi
func SetupRoutes(productHandler *handlers.ProductHandler) http.Handler {
	// Create router
	router := mux.NewRouter()
	
	// Apply global middlewares
	router.Use(middleware.Logger)
	router.Use(middleware.Recovery)
	router.Use(middleware.CORS)
	router.Use(middleware.RateLimit) // Rate limiting: 360 requests per minute
	
	// API routes
	api := router.PathPrefix("/api").Subrouter()
	
	// Product routes
	api.HandleFunc("/products", productHandler.GetAll).Methods("GET")
	api.HandleFunc("/products/search", productHandler.Search).Methods("GET")
	api.HandleFunc("/products/{id}", productHandler.GetByID).Methods("GET")
	api.HandleFunc("/products", productHandler.Create).Methods("POST")
	api.HandleFunc("/products/{id}", productHandler.Update).Methods("PUT")
	api.HandleFunc("/products/{id}", productHandler.Delete).Methods("DELETE")
	api.HandleFunc("/products/{id}/upload", productHandler.UploadImage).Methods("POST")
	api.HandleFunc("/products/compress", productHandler.CompressAllImages).Methods("POST")
	
	// Static files (uploaded files)
	router.PathPrefix("/uploads/").Handler(http.StripPrefix("/uploads/", http.FileServer(http.Dir("./uploads"))))
	
	// Health check endpoint
	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}).Methods("GET")
	
	return router
}
