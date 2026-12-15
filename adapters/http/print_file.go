package http

import (
	"context"
	"encoding/json"
	"go3d/internal/application/commands"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type PrintFileHandler struct {
	uploadCommand *commands.UploadPrintCommand
}

func NewPrintFileHandler(
	uploadCommand *commands.UploadPrintCommand,
) *PrintFileHandler {
	return &PrintFileHandler{
		uploadCommand: uploadCommand,
	}
}

const (
	maxUploadSize = 100 << 20 // 100 MB
	uploadDir     = "./files/uploads"
)

func (h *PrintFileHandler) UploadPrint(w http.ResponseWriter, r *http.Request) {
	// Limit request size
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)

	if err := r.ParseMultipartForm(maxUploadSize); err != nil {
		http.Error(w, "File too large or invalid upload", http.StatusBadRequest)
		return
	}

	// Retrieve uploaded file
	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Missing file field", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Generate a safe destination filename
	filename := filepath.Base(header.Filename)
	if filename == "." || filename == string(filepath.Separator) || filename == "" {
		http.Error(w, "Invalid filename", http.StatusBadRequest)
		return
	}

	if !strings.EqualFold(filepath.Ext(filename), ".gcode") {
		http.Error(w, "Only .gcode files are supported", http.StatusBadRequest)
		return
	}

	// Create upload directory
	if err := os.MkdirAll(uploadDir, 0750); err != nil {
		http.Error(w, "Could not create upload directory", http.StatusInternalServerError)
		return
	}

	dst, err := os.CreateTemp(uploadDir, "upload-*"+filepath.Ext(filename))
	if err != nil {
		http.Error(w, "Could not create file", http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	// Copy uploaded contents
	size, err := io.Copy(dst, file)
	if err != nil {
		_ = os.Remove(dst.Name())
		http.Error(w, "Could not save file", http.StatusInternalServerError)
		return
	}

	input := commands.UploadPrintInput{
		UploadFilepath:   dst.Name(),
		OriginalFilename: header.Filename,
	}

	// Call command
	if err := h.uploadCommand.Execute(context.Background(), input); err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}

	// Return response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	_ = json.NewEncoder(w).Encode(map[string]any{
		"message":  "File uploaded successfully",
		"filename": filepath.Base(dst.Name()),
		"size":     size,
	})
}
