package handler

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"

	"github.com/FGPF0307/omnishelf/backend/internal/model"
)

const maxUploadBytes = 5 << 20 // 5 MB

var allowedImageExt = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

type savedUpload struct {
	RelPath      string
	OriginalName string
	MimeType     string
	SizeBytes    int64
}

func saveUploadedImage(baseDir, subdir string, file multipart.File, hdr *multipart.FileHeader) (*savedUpload, error) {
	if hdr.Size > maxUploadBytes {
		return nil, &model.ValidationError{Message: "Ukuran file gambar maksimal 5 MB."}
	}

	limited := io.LimitReader(file, maxUploadBytes+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, &model.ValidationError{Message: "File gambar tidak boleh kosong."}
	}
	if int64(len(data)) > maxUploadBytes {
		return nil, &model.ValidationError{Message: "Ukuran file gambar maksimal 5 MB."}
	}

	mimeType := http.DetectContentType(data)
	ext, ok := allowedImageExt[mimeType]
	if !ok {
		return nil, &model.ValidationError{Message: "Format gambar harus JPG, PNG, atau WebP."}
	}

	targetDir := filepath.Join(baseDir, subdir)
	if err := os.MkdirAll(targetDir, 0o750); err != nil {
		return nil, err
	}

	var rnd [12]byte
	if _, err := rand.Read(rnd[:]); err != nil {
		return nil, err
	}
	filename := hex.EncodeToString(rnd[:]) + ext
	fullPath := filepath.Join(targetDir, filename)

	if err := os.WriteFile(fullPath, data, 0o640); err != nil {
		return nil, err
	}

	return &savedUpload{
		RelPath:      filepath.ToSlash(filepath.Join(subdir, filename)),
		OriginalName: filepath.Base(hdr.Filename),
		MimeType:     mimeType,
		SizeBytes:    int64(len(data)),
	}, nil
}

func serveSafeFile(w http.ResponseWriter, r *http.Request, baseDir, relPath string) {
	cleanBase := filepath.Clean(baseDir)
	fullPath := filepath.Clean(filepath.Join(cleanBase, filepath.FromSlash(relPath)))
	rel, err := filepath.Rel(cleanBase, fullPath)
	if err != nil || rel == ".." || len(rel) >= 3 && rel[:3] == ".."+string(filepath.Separator) {
		writeError(w, http.StatusForbidden, "forbidden", "Akses file ditolak.")
		return
	}
	if _, err := os.Stat(fullPath); errors.Is(err, os.ErrNotExist) {
		writeError(w, http.StatusNotFound, "not_found", "File tidak ditemukan.")
		return
	}
	http.ServeFile(w, r, fullPath)
}
