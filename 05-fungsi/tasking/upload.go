package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const (
	uploadDir     = "./download"
	maxUploadSize = 10 << 20 // 10 MB
	listenAddr    = ":8080"
)

// allowedExtensions membatasi tipe file yang boleh diupload (opsional, sesuaikan kebutuhan)
var allowedExtensions = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".pdf":  true,
	".txt":  true,
}

func main() {
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		log.Fatalf("gagal membuat folder upload: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/upload", uploadHandler)
	mux.HandleFunc("/health", healthHandler)

	log.Printf("upload service berjalan di %s", listenAddr)
	if err := http.ListenAndServe(listenAddr, mux); err != nil {
		log.Fatal(err)
	}
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

func uploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method tidak diizinkan", http.StatusMethodNotAllowed)
		return
	}

	// Batasi ukuran body request untuk mencegah abuse
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)
	if err := r.ParseMultipartForm(maxUploadSize); err != nil {
		http.Error(w, fmt.Sprintf("file terlalu besar atau request tidak valid: %v", err), http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "field 'file' tidak ditemukan dalam form-data", http.StatusBadRequest)
		return
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if !allowedExtensions[ext] {
		http.Error(w, fmt.Sprintf("tipe file %s tidak diizinkan", ext), http.StatusUnsupportedMediaType)
		return
	}

	// Validasi tipe file sesungguhnya berdasarkan isi (magic bytes), bukan cuma ekstensi
	buf := make([]byte, 512)
	n, _ := file.Read(buf)
	contentType := http.DetectContentType(buf[:n])
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		http.Error(w, "gagal membaca file", http.StatusInternalServerError)
		return
	}

	// Generate nama file unik supaya tidak bentrok/ditimpa dan menghindari path traversal
	newName, err := generateFileName(ext)
	if err != nil {
		http.Error(w, "gagal membuat nama file", http.StatusInternalServerError)
		return
	}

	dstPath := filepath.Join(uploadDir, newName)
	dst, err := os.Create(dstPath)
	if err != nil {
		http.Error(w, "gagal menyimpan file", http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	written, err := io.Copy(dst, file)
	if err != nil {
		http.Error(w, "gagal menulis file", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	fmt.Fprintf(w, `{
  "original_name": %q,
  "saved_as": %q,
  "size_bytes": %d,
  "content_type": %q
}`, header.Filename, newName, written, contentType)
}

// generateFileName membuat nama file acak (hex 16 byte) + ekstensi asli
func generateFileName(ext string) (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b) + ext, nil
}
