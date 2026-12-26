package handlers

import (
	"errors"
	"mime/multipart"
	"net/http"
	"path/filepath"
)

// detectImageExtension sniffs the real file content and returns the matching
// extension only when the content is a supported image type.
func detectImageExtension(fh *multipart.FileHeader) (string, error) {
	f, err := fh.Open()
	if err != nil {
		return "", err
	}
	defer f.Close()

	buf := make([]byte, 512)
	n, _ := f.Read(buf)
	switch http.DetectContentType(buf[:n]) {
	case "image/jpeg":
		return ".jpg", nil
	case "image/png":
		return ".png", nil
	case "image/webp":
		return ".webp", nil
	default:
		return "", errors.New("unsupported image content")
	}
}

// validatePDFFile checks the .pdf extension and the %PDF- magic bytes.
func validatePDFFile(fh *multipart.FileHeader) error {
	if filepath.Ext(fh.Filename) != ".pdf" {
		return errors.New("only .pdf files are allowed")
	}
	f, err := fh.Open()
	if err != nil {
		return err
	}
	defer f.Close()

	header := make([]byte, 5)
	n, _ := f.Read(header)
	if n < 5 || string(header[:n]) != "%PDF-" {
		return errors.New("file content is not a valid PDF")
	}
	return nil
}
