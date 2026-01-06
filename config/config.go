package config

import (
	"os"
	"strconv"
)

type Config struct {
	// Server Config
	ServerPort string
	
	// Database Config
	DBHost     string
	DBPort     int
	DBUser     string
	DBPassword string
	DBName     string
	
	// Upload Config
	UploadDir     string
	MaxUploadSize int64 // in bytes
	AllowedTypes  []string
}

// GetConfig mengembalikan konfigurasi aplikasi
// Bisa dari environment variable atau default value
func GetConfig() *Config {
	return &Config{
		// Server
		ServerPort: getEnv("SERVER_PORT", "8080"),
		
		// Database
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnvInt("DB_PORT", 3305),
		DBUser:     getEnv("DB_USER", "root"),
		DBPassword: getEnv("DB_PASSWORD", ""),
		DBName:     getEnv("DB_NAME", "go_study"),
		
		// Upload
		UploadDir:     getEnv("UPLOAD_DIR", "./uploads"),
		MaxUploadSize: getEnvInt64("MAX_UPLOAD_SIZE", 10*1024*1024), // 10MB default
		AllowedTypes:  []string{".jpg", ".jpeg", ".png", ".gif", ".pdf", ".doc", ".docx"},
	}
}

// Helper functions untuk get environment variables
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

func getEnvInt(key string, defaultValue int) int {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	intValue, err := strconv.Atoi(value)
	if err != nil {
		return defaultValue
	}
	return intValue
}

func getEnvInt64(key string, defaultValue int64) int64 {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	intValue, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return defaultValue
	}
	return intValue
}
