package controllers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"Login-Module/services"
	"Login-Module/utils"
)

type FileController struct {
	Service services.FileService
}

func (c *FileController) UploadFile(w http.ResponseWriter, r *http.Request) {

	// ===== 1. Auth =====
	email := utils.GetEmailFromContext(r)
	if email == "" {
		utils.Logger.Println("ERROR: Unauthorized access")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// ===== DEBUG: Content-Type =====
	utils.Logger.Println("Content-Type:", r.Header.Get("Content-Type"))

	// ===== 2. Limit Request Size =====
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1-MB

	// ===== 3. Parse Form =====
	err := r.ParseMultipartForm(1 << 20)
	if err != nil {
		utils.Logger.Println("REAL ERROR (ParseMultipartForm):", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// ===== 4. Get File =====
	file, header, err := r.FormFile("file")
	if err != nil {
		utils.Logger.Println("REAL ERROR (FormFile):", err)
		http.Error(w, "File not found", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// ===== 5. Validate Extension =====
	ext := strings.ToLower(filepath.Ext(header.Filename))
	if ext != ".pdf" {
		utils.Logger.Println("ERROR: Invalid file extension:", ext)
		http.Error(w, "Only PDF files allowed", http.StatusBadRequest)
		return
	}

	// ===== 6. Validate Content-Type =====
	buffer := make([]byte, 512)
	_, err = file.Read(buffer)
	if err != nil && err != io.EOF {
		utils.Logger.Println("ERROR: Failed to read file:", err)
		http.Error(w, "Failed to read file", http.StatusBadRequest)
		return
	}

	fileType := http.DetectContentType(buffer)
	if fileType != "application/pdf" {
		utils.Logger.Println("ERROR: Invalid MIME type:", fileType)
		http.Error(w, "Invalid PDF file", http.StatusBadRequest)
		return
	}

	// Reset file pointer
	file.Seek(0, 0)

	// ===== 7. Create Folder =====
	err = os.MkdirAll("./uploads", os.ModePerm)
	if err != nil {
		utils.Logger.Println("ERROR: Failed to create uploads folder:", err)
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}

	// ===== 8. Generate Safe Filename =====
	filename := fmt.Sprintf("%d_%s", time.Now().Unix(), header.Filename)
	filePath := filepath.Join("uploads", filename)

	// ===== 9. Save File =====
	dst, err := os.Create(filePath)
	if err != nil {
		utils.Logger.Println("ERROR: File creation failed:", err)
		http.Error(w, "Failed to save file", http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	_, err = io.Copy(dst, file)
	if err != nil {
		utils.Logger.Println("ERROR: File copy failed:", err)
		http.Error(w, "Error saving file", http.StatusInternalServerError)
		return
	}

	// ===== 10. Save Path in DB =====
	err = c.Service.SaveFilePath(email, filePath)
	if err != nil {
		utils.Logger.Println("ERROR: DB update failed:", err)
		http.Error(w, "Failed to save file info", http.StatusInternalServerError)
		return
	}

	// ===== 11. Success =====
	utils.Logger.Println("SUCCESS: File uploaded:", filePath)
	w.Write([]byte("PDF uploaded successfully"))

}
