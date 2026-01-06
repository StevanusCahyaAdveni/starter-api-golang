package helpers

import (
	"encoding/json"
	"net/http"
)

// Response adalah struktur standard untuk API response
type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// SuccessResponse mengirim response sukses dengan data
func SuccessResponse(w http.ResponseWriter, data interface{}, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	
	response := Response{
		Success: true,
		Message: message,
		Data:    data,
	}
	
	json.NewEncoder(w).Encode(response)
}

// CreatedResponse mengirim response untuk resource yang baru dibuat
func CreatedResponse(w http.ResponseWriter, data interface{}, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	
	response := Response{
		Success: true,
		Message: message,
		Data:    data,
	}
	
	json.NewEncoder(w).Encode(response)
}

// ErrorResponse mengirim response error
func ErrorResponse(w http.ResponseWriter, statusCode int, errorMessage string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	
	response := Response{
		Success: false,
		Error:   errorMessage,
	}
	
	json.NewEncoder(w).Encode(response)
}

// BadRequestResponse mengirim response 400 Bad Request
func BadRequestResponse(w http.ResponseWriter, message string) {
	ErrorResponse(w, http.StatusBadRequest, message)
}

// NotFoundResponse mengirim response 404 Not Found
func NotFoundResponse(w http.ResponseWriter, message string) {
	ErrorResponse(w, http.StatusNotFound, message)
}

// UnauthorizedResponse mengirim response 401 Unauthorized
func UnauthorizedResponse(w http.ResponseWriter, message string) {
	ErrorResponse(w, http.StatusUnauthorized, message)
}

// InternalServerErrorResponse mengirim response 500 Internal Server Error
func InternalServerErrorResponse(w http.ResponseWriter, message string) {
	ErrorResponse(w, http.StatusInternalServerError, message)
}

// ValidationErrorResponse mengirim response untuk validation error
func ValidationErrorResponse(w http.ResponseWriter, errors map[string]string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnprocessableEntity)
	
	response := Response{
		Success: false,
		Message: "Validation failed",
		Data:    errors,
	}
	
	json.NewEncoder(w).Encode(response)
}

// SimpleSuccessResponse mengirim response sukses sederhana tanpa data
func SimpleSuccessResponse(w http.ResponseWriter, message string) {
	SuccessResponse(w, nil, message)
}

// PaginatedResponse adalah struktur untuk response dengan pagination
type PaginatedResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data"`
	Meta    Pagination  `json:"meta"`
}

// Pagination berisi informasi pagination
type Pagination struct {
	CurrentPage int   `json:"current_page"`
	PerPage     int   `json:"per_page"`
	Total       int64 `json:"total"`
	TotalPages  int   `json:"total_pages"`
}

// PaginatedSuccessResponse mengirim response dengan pagination
func PaginatedSuccessResponse(w http.ResponseWriter, data interface{}, pagination Pagination, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	
	response := PaginatedResponse{
		Success: true,
		Message: message,
		Data:    data,
		Meta:    pagination,
	}
	
	json.NewEncoder(w).Encode(response)
}
