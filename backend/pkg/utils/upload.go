// Package utils holds small, dependency-free helpers shared across
// handlers.
package utils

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
)

// UploadDir is where uploaded media is stored. It's a var (not a const) so
// tests and alternate deployments can override it before calling
// SaveUpload.
var UploadDir = "backend/uploads"

// allowedUploadTypes maps sniffed MIME types to the file extension we store
// them with. Only these image formats are accepted for post/comment/avatar
// uploads.
var allowedUploadTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/gif":  ".gif",
}

const maxUploadSize = 10 << 20 // 10 MiB

// ErrUnsupportedType is returned when the uploaded file's sniffed content
// type isn't JPEG, PNG, or GIF.
var ErrUnsupportedType = errors.New("unsupported file type: only JPEG, PNG and GIF are allowed")

// ErrFileTooLarge is returned when the uploaded file exceeds maxUploadSize.
var ErrFileTooLarge = fmt.Errorf("file exceeds maximum upload size of %d bytes", maxUploadSize)

// SaveUpload validates and persists an uploaded image/GIF, returning the
// path it was stored at (suitable for saving on the owning post, comment,
// or profile record).
//
// The content type is sniffed from the file's actual bytes rather than
// trusted from the client-supplied header or filename extension, and the
// stored filename is randomly generated rather than derived from user
// input, to avoid path traversal / overwrite issues.
func SaveUpload(fileHeader *multipart.FileHeader) (string, error) {
	if fileHeader.Size > maxUploadSize {
		return "", ErrFileTooLarge
	}

	src, err := fileHeader.Open()
	if err != nil {
		return "", fmt.Errorf("opening uploaded file: %w", err)
	}
	defer src.Close()

	sniff := make([]byte, 512)
	n, err := io.ReadFull(src, sniff)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return "", fmt.Errorf("reading uploaded file: %w", err)
	}
	contentType := http.DetectContentType(sniff[:n])

	ext, ok := allowedUploadTypes[contentType]
	if !ok {
		return "", ErrUnsupportedType
	}

	if _, err := src.Seek(0, io.SeekStart); err != nil {
		return "", fmt.Errorf("rewinding uploaded file: %w", err)
	}

	if err := os.MkdirAll(UploadDir, 0o755); err != nil {
		return "", fmt.Errorf("creating upload directory: %w", err)
	}

	name, err := randomFilename(ext)
	if err != nil {
		return "", err
	}
	destPath := filepath.Join(UploadDir, name)

	dst, err := os.OpenFile(destPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return "", fmt.Errorf("creating destination file: %w", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		dst.Close()
		os.Remove(destPath)
		return "", fmt.Errorf("writing destination file: %w", err)
	}

	return destPath, nil
}

func randomFilename(ext string) (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generating filename: %w", err)
	}
	return hex.EncodeToString(b) + ext, nil
}
