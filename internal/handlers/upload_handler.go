package handlers

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"pix2prompt-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

const maxUploadBytes = 5 * 1024 * 1024

type UploadHandler struct {
	uploadDir string
}

func NewUploadHandler(uploadDir string) *UploadHandler {
	return &UploadHandler{uploadDir: uploadDir}
}

type UploadedFileDTO struct {
	FilePath string `json:"file_path"`
	FileName string `json:"file_name"`
	MimeType string `json:"mime_type"`
	FileSize int64  `json:"file_size"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
}

func (h *UploadHandler) Upload(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxUploadBytes+1024*64)

	fileHeader, err := c.FormFile("file")
	if err != nil {
		utils.RespondError(c, http.StatusBadRequest, "INVALID_UPLOAD", "Provide an image file under the 'file' form field (max 5 MB).")
		return
	}

	if fileHeader.Size > maxUploadBytes {
		utils.RespondError(c, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", "Image exceeds the 5 MB maximum upload limit.")
		return
	}

	src, err := fileHeader.Open()
	if err != nil {
		utils.RespondError(c, http.StatusBadRequest, "UPLOAD_READ_ERROR", "Unable to read uploaded file stream.")
		return
	}
	defer src.Close()

	data, err := io.ReadAll(io.LimitReader(src, maxUploadBytes+1))
	if err != nil {
		utils.RespondError(c, http.StatusBadRequest, "UPLOAD_READ_ERROR", "Failed while reading uploaded image bytes.")
		return
	}
	if int64(len(data)) > maxUploadBytes {
		utils.RespondError(c, http.StatusRequestEntityTooLarge, "FILE_TOO_LARGE", "Image exceeds the 5 MB maximum upload limit.")
		return
	}
	if len(data) < 16 {
		utils.RespondError(c, http.StatusBadRequest, "INVALID_IMAGE", "Uploaded file is empty or truncated.")
		return
	}

	mimeType := http.DetectContentType(data)
	ext := ""
	switch mimeType {
	case "image/png":
		ext = ".png"
	case "image/jpeg":
		ext = ".jpg"
	case "image/webp":
		ext = ".webp"
	default:
		utils.RespondError(c, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE", "Only PNG, JPEG, and WebP images are supported.")
		return
	}

	width, height := detectImageDimensions(data, mimeType)

	if err := os.MkdirAll(h.uploadDir, 0o755); err != nil {
		utils.RespondError(c, http.StatusInternalServerError, "STORAGE_ERROR", "Unable to prepare upload storage directory.")
		return
	}

	randBytes := make([]byte, 6)
	_, _ = rand.Read(randBytes)
	storedName := fmt.Sprintf("ui-%d-%s%s", time.Now().UnixMilli(), hex.EncodeToString(randBytes), ext)
	destPath := filepath.Join(h.uploadDir, storedName)

	if err := os.WriteFile(destPath, data, 0o644); err != nil {
		utils.RespondError(c, http.StatusInternalServerError, "STORAGE_ERROR", "Failed to save image to disk.")
		return
	}

	utils.RespondData(c, http.StatusCreated, UploadedFileDTO{
		FilePath: "/uploads/" + storedName,
		FileName: fileHeader.Filename,
		MimeType: mimeType,
		FileSize: int64(len(data)),
		Width:    width,
		Height:   height,
	})
}

func detectImageDimensions(data []byte, mimeType string) (int, int) {
	if mimeType == "image/webp" {
		if w, h, ok := parseWebPDimensions(data); ok {
			return w, h
		}
		return 1280, 800
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
		return 1280, 800
	}
	return cfg.Width, cfg.Height
}

func parseWebPDimensions(data []byte) (int, int, bool) {
	if len(data) < 30 || string(data[0:4]) != "RIFF" || string(data[8:12]) != "WEBP" {
		return 0, 0, false
	}
	chunk := string(data[12:16])
	switch chunk {
	case "VP8X":
		w := 1 + int(uint32(data[24])|uint32(data[25])<<8|uint32(data[26])<<16)
		h := 1 + int(uint32(data[27])|uint32(data[28])<<8|uint32(data[29])<<16)
		return w, h, w > 0 && h > 0
	case "VP8 ":
		if len(data) >= 30 {
			w := int(binary.LittleEndian.Uint16(data[26:28]) & 0x3fff)
			h := int(binary.LittleEndian.Uint16(data[28:30]) & 0x3fff)
			return w, h, w > 0 && h > 0
		}
	case "VP8L":
		if len(data) >= 25 {
			bits := binary.LittleEndian.Uint32(data[21:25])
			w := int(bits&0x3fff) + 1
			h := int((bits>>14)&0x3fff) + 1
			return w, h, w > 0 && h > 0
		}
	}
	return 0, 0, false
}
