package helpers

import (
	"archive/zip"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"time"
)

// UploadFile meng-upload file ke server
// Mengembalikan path file yang tersimpan
func UploadFile(file multipart.File, header *multipart.FileHeader, uploadDir string, allowedTypes []string) (string, error) {
	// Validasi tipe file
	if !ValidateFileExtension(header.Filename, allowedTypes) {
		return "", fmt.Errorf("file type not allowed")
	}
	
	// Sanitize filename
	filename := SanitizeFilename(header.Filename)
	
	// Generate unique filename dengan timestamp
	ext := filepath.Ext(filename)
	nameWithoutExt := filename[:len(filename)-len(ext)]
	uniqueFilename := fmt.Sprintf("%s_%d%s", nameWithoutExt, time.Now().Unix(), ext)
	
	// Buat direktori jika belum ada
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create directory: %v", err)
	}
	
	// Full path file
	filePath := filepath.Join(uploadDir, uniqueFilename)
	
	// Buat file destination
	dst, err := os.Create(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %v", err)
	}
	defer dst.Close()
	
	// Copy file content
	if _, err := io.Copy(dst, file); err != nil {
		return "", fmt.Errorf("failed to save file: %v", err)
	}
	
	return filePath, nil
}

// UploadMultipleFiles meng-upload multiple files sekaligus
func UploadMultipleFiles(files []*multipart.FileHeader, uploadDir string, allowedTypes []string) ([]string, error) {
	var uploadedFiles []string
	
	for _, fileHeader := range files {
		file, err := fileHeader.Open()
		if err != nil {
			// Rollback: hapus file yang sudah terupload
			for _, uploadedFile := range uploadedFiles {
				os.Remove(uploadedFile)
			}
			return nil, fmt.Errorf("failed to open file %s: %v", fileHeader.Filename, err)
		}
		defer file.Close()
		
		filePath, err := UploadFile(file, fileHeader, uploadDir, allowedTypes)
		if err != nil {
			// Rollback: hapus file yang sudah terupload
			for _, uploadedFile := range uploadedFiles {
				os.Remove(uploadedFile)
			}
			return nil, err
		}
		
		uploadedFiles = append(uploadedFiles, filePath)
	}
	
	return uploadedFiles, nil
}

// DeleteFile menghapus file dari server
func DeleteFile(filePath string) error {
	if filePath == "" {
		return nil
	}
	
	// Check if file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil // File tidak ada, tidak perlu dihapus
	}
	
	return os.Remove(filePath)
}

// CompressFiles mengkompress multiple files menjadi ZIP
func CompressFiles(filePaths []string, outputZipPath string) error {
	// Buat direktori output jika belum ada
	outputDir := filepath.Dir(outputZipPath)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %v", err)
	}
	
	// Buat ZIP file
	zipFile, err := os.Create(outputZipPath)
	if err != nil {
		return fmt.Errorf("failed to create zip file: %v", err)
	}
	defer zipFile.Close()
	
	// Create ZIP writer
	zipWriter := zip.NewWriter(zipFile)
	defer zipWriter.Close()
	
	// Add each file to ZIP
	for _, filePath := range filePaths {
		if err := addFileToZip(zipWriter, filePath); err != nil {
			return fmt.Errorf("failed to add file %s to zip: %v", filePath, err)
		}
	}
	
	return nil
}

// addFileToZip helper function untuk menambahkan file ke ZIP
func addFileToZip(zipWriter *zip.Writer, filename string) error {
	// Open file
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()
	
	// Get file info
	info, err := file.Stat()
	if err != nil {
		return err
	}
	
	// Create header
	header, err := zip.FileInfoHeader(info)
	if err != nil {
		return err
	}
	
	// Set file name in ZIP (only basename)
	header.Name = filepath.Base(filename)
	header.Method = zip.Deflate
	
	// Create writer for this file
	writer, err := zipWriter.CreateHeader(header)
	if err != nil {
		return err
	}
	
	// Copy file content to ZIP
	_, err = io.Copy(writer, file)
	return err
}

// CompressDirectory mengkompress seluruh direktori menjadi ZIP
func CompressDirectory(sourceDir string, outputZipPath string) error {
	// Buat direktori output jika belum ada
	outputDir := filepath.Dir(outputZipPath)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %v", err)
	}
	
	// Buat ZIP file
	zipFile, err := os.Create(outputZipPath)
	if err != nil {
		return fmt.Errorf("failed to create zip file: %v", err)
	}
	defer zipFile.Close()
	
	// Create ZIP writer
	zipWriter := zip.NewWriter(zipFile)
	defer zipWriter.Close()
	
	// Walk through directory
	return filepath.Walk(sourceDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		
		// Skip directories
		if info.IsDir() {
			return nil
		}
		
		// Create header
		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		
		// Set relative path in ZIP
		relPath, err := filepath.Rel(sourceDir, path)
		if err != nil {
			return err
		}
		header.Name = relPath
		header.Method = zip.Deflate
		
		// Create writer for this file
		writer, err := zipWriter.CreateHeader(header)
		if err != nil {
			return err
		}
		
		// Open and copy file
		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer file.Close()
		
		_, err = io.Copy(writer, file)
		return err
	})
}

// GetFileSize mengembalikan ukuran file dalam bytes
func GetFileSize(filePath string) (int64, error) {
	info, err := os.Stat(filePath)
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}

// FileExists memeriksa apakah file ada
func FileExists(filePath string) bool {
	_, err := os.Stat(filePath)
	return !os.IsNotExist(err)
}
