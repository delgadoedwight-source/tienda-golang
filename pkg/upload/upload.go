package upload

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// Config configuración del almacenamiento de imágenes.
type Config struct {
	UploadDir string
	BaseURL   string
}

// SaveImage guarda una imagen en disco validando tipo MIME (PNG/JPG).
// Si no hay bucket configurado, se simula guardando en disco local.
func SaveImage(file *multipart.FileHeader, cfg Config) (string, error) {
	if file == nil {
		return "", errors.New("no file provided")
	}

	src, err := file.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	// Leer primeros 512 bytes para detectar MIME
	buffer := make([]byte, 512)
	n, err := src.Read(buffer)
	if err != nil && err != io.EOF {
		return "", err
	}
	mimeType := http.DetectContentType(buffer[:n])
	if mimeType != "image/png" && mimeType != "image/jpeg" {
		return "", errors.New("invalid file type: only PNG and JPG are allowed")
	}

	if _, err := src.Seek(0, io.SeekStart); err != nil {
		return "", err
	}

	ext := ".jpg"
	if mimeType == "image/png" {
		ext = ".png"
	}

	uploadDir := cfg.UploadDir
	if uploadDir == "" {
		uploadDir = "./uploads"
	}
	if err := os.MkdirAll(uploadDir, 0o755); err != nil {
		return "", err
	}

	name := randomName() + ext
	dstPath := filepath.Join(uploadDir, name)

	dst, err := os.Create(dstPath)
	if err != nil {
		return "", err
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return "", err
	}

	baseURL := strings.TrimRight(cfg.BaseURL, "/")
	if baseURL == "" {
		baseURL = ""
	}
	if baseURL != "" {
		return fmt.Sprintf("%s/%s", baseURL, name), nil
	}
	return "/uploads/" + name, nil
}

func randomName() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return hex.EncodeToString([]byte(fmt.Sprintf("%d", os.Getpid())))
	}
	return hex.EncodeToString(b)
}
