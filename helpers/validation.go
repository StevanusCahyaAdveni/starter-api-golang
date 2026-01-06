package helpers

import (
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
)

// ValidateRequired memeriksa apakah string tidak kosong
func ValidateRequired(value string, fieldName string) (bool, string) {
	if strings.TrimSpace(value) == "" {
		return false, fieldName + " is required"
	}
	return true, ""
}

// ValidateMinLength memeriksa panjang minimum string
func ValidateMinLength(value string, minLength int, fieldName string) (bool, string) {
	if len(value) < minLength {
		return false, fieldName + " must be at least " + string(rune(minLength)) + " characters"
	}
	return true, ""
}

// ValidateMaxLength memeriksa panjang maksimum string
func ValidateMaxLength(value string, maxLength int, fieldName string) (bool, string) {
	if len(value) > maxLength {
		return false, fieldName + " must not exceed " + string(rune(maxLength)) + " characters"
	}
	return true, ""
}

// ValidateEmail memvalidasi format email
func ValidateEmail(email string) bool {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	return emailRegex.MatchString(email)
}

// ValidateNumeric memeriksa apakah nilai positif
func ValidateNumeric(value float64, fieldName string) (bool, string) {
	if value < 0 {
		return false, fieldName + " must be a positive number"
	}
	return true, ""
}

// ValidatePositive memeriksa apakah nilai lebih dari 0
func ValidatePositive(value float64, fieldName string) (bool, string) {
	if value <= 0 {
		return false, fieldName + " must be greater than 0"
	}
	return true, ""
}

// ValidateFileExtension memvalidasi ekstensi file
func ValidateFileExtension(filename string, allowedExtensions []string) bool {
	ext := strings.ToLower(filepath.Ext(filename))
	for _, allowed := range allowedExtensions {
		if ext == strings.ToLower(allowed) {
			return true
		}
	}
	return false
}

// SanitizeString membersihkan string dari karakter berbahaya
func SanitizeString(input string) string {
	// Trim whitespace
	input = strings.TrimSpace(input)
	
	// Remove SQL injection characters
	dangerousChars := regexp.MustCompile(`[';\"\\<>]`)
	input = dangerousChars.ReplaceAllString(input, "")
	
	return input
}

// SanitizeFilename membersihkan nama file
func SanitizeFilename(filename string) string {
	// Get only the base name (remove path)
	filename = filepath.Base(filename)
	
	// Remove invalid filename characters
	invalidChars := regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f]`)
	filename = invalidChars.ReplaceAllString(filename, "_")
	
	// Limit filename length
	if len(filename) > 200 {
		ext := filepath.Ext(filename)
		name := filename[:200-len(ext)]
		filename = name + ext
	}
	
	return filename
}

// ValidateAlphanumeric memeriksa apakah string hanya berisi huruf dan angka
func ValidateAlphanumeric(value string, fieldName string) (bool, string) {
	for _, char := range value {
		if !unicode.IsLetter(char) && !unicode.IsNumber(char) && !unicode.IsSpace(char) {
			return false, fieldName + " must contain only letters, numbers, and spaces"
		}
	}
	return true, ""
}

// ValidatePhone memvalidasi nomor telepon (format Indonesia)
func ValidatePhone(phone string) bool {
	// Remove common separators
	phone = strings.ReplaceAll(phone, "-", "")
	phone = strings.ReplaceAll(phone, " ", "")
	phone = strings.ReplaceAll(phone, "+", "")
	
	// Check if it starts with 08 or 628 or 62
	phoneRegex := regexp.MustCompile(`^(08|628|62)\d{8,12}$`)
	return phoneRegex.MatchString(phone)
}

// ValidateURL memvalidasi format URL
func ValidateURL(url string) bool {
	urlRegex := regexp.MustCompile(`^https?://[a-zA-Z0-9\-\.]+\.[a-zA-Z]{2,}(/.*)?$`)
	return urlRegex.MatchString(url)
}

// ValidationErrors menyimpan error validation
type ValidationErrors map[string]string

// Add menambahkan error ke map
func (ve ValidationErrors) Add(field, message string) {
	ve[field] = message
}

// HasErrors memeriksa apakah ada error
func (ve ValidationErrors) HasErrors() bool {
	return len(ve) > 0
}

// NewValidationErrors membuat instance baru ValidationErrors
func NewValidationErrors() ValidationErrors {
	return make(ValidationErrors)
}
