package middleware

import (
	"log"
	"net/http"
	"time"
)

// Logger middleware untuk log setiap HTTP request
func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		
		// Log request
		log.Printf("➡️  %s %s %s", r.Method, r.RequestURI, r.RemoteAddr)
		
		// Call next handler
		next.ServeHTTP(w, r)
		
		// Log duration
		duration := time.Since(start)
		log.Printf("⬅️  %s %s - Completed in %v", r.Method, r.RequestURI, duration)
	})
}

// Recovery middleware untuk recover dari panic
func Recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("❌ PANIC: %v", err)
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
		}()
		
		next.ServeHTTP(w, r)
	})
}
