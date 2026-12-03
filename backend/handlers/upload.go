package handlers

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/stjoseph-khulna/school-website/backend/utils"
)

// Allowed upload types, detected from the file's bytes (not its name or the
// client-supplied Content-Type). SVG is deliberately excluded: it can contain scripts.
var allowedUploads = map[string]string{
	"image/jpeg":      ".jpg",
	"image/png":       ".png",
	"image/gif":       ".gif",
	"image/webp":      ".webp",
	"application/pdf": ".pdf",
}

// Upload stores an image or PDF under UPLOAD_DIR/YYYY/MM/ with a random name
// and returns its public URL (/uploads/...).
func (h *Handler) Upload(w http.ResponseWriter, r *http.Request) {
	maxBytes := h.Cfg.MaxUploadMB << 20
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes+(1<<20))
	if err := r.ParseMultipartForm(2 << 20); err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			utils.WriteError(w, utils.NewError(http.StatusRequestEntityTooLarge, fmt.Sprintf("File is larger than %d MB.", h.Cfg.MaxUploadMB)))
			return
		}
		utils.WriteError(w, utils.NewError(http.StatusBadRequest, "Expected a multipart form with a 'file' field."))
		return
	}
	defer r.MultipartForm.RemoveAll()

	file, header, err := r.FormFile("file")
	if err != nil {
		utils.WriteError(w, utils.NewError(http.StatusBadRequest, "No file uploaded."))
		return
	}
	defer file.Close()
	if header.Size > maxBytes {
		utils.WriteError(w, utils.NewError(http.StatusRequestEntityTooLarge, fmt.Sprintf("File is larger than %d MB.", h.Cfg.MaxUploadMB)))
		return
	}

	head := make([]byte, 512)
	n, _ := io.ReadFull(file, head)
	contentType := http.DetectContentType(head[:n])
	ext, ok := allowedUploads[contentType]
	if !ok {
		utils.WriteError(w, utils.NewError(http.StatusUnsupportedMediaType, "Only JPEG, PNG, GIF, WebP images and PDF files are allowed."))
		return
	}
	if kind := r.FormValue("kind"); kind == "image" && ext == ".pdf" || kind == "pdf" && ext != ".pdf" {
		utils.WriteError(w, utils.NewError(http.StatusUnsupportedMediaType, "Wrong file type for this field."))
		return
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		utils.WriteError(w, err)
		return
	}

	sub := time.Now().Format("2006/01")
	dir := filepath.Join(h.Cfg.UploadDir, filepath.FromSlash(sub))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		utils.WriteError(w, err)
		return
	}
	name := utils.RandomToken(12) + ext
	dst, err := os.OpenFile(filepath.Join(dir, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		utils.WriteError(w, err)
		return
	}
	if _, err := io.Copy(dst, file); err != nil {
		dst.Close()
		utils.WriteError(w, err)
		return
	}
	if err := dst.Close(); err != nil {
		utils.WriteError(w, err)
		return
	}

	original := filepath.Base(header.Filename)
	original = strings.Map(func(r rune) rune {
		if strings.ContainsRune(`<>"'\/`, r) {
			return -1
		}
		return r
	}, original)
	utils.WriteJSON(w, http.StatusCreated, map[string]any{
		"url":          "/uploads/" + sub + "/" + name,
		"name":         original,
		"content_type": contentType,
		"size":         header.Size,
	})
}
