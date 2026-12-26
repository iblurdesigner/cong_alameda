package handlers

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func makeFileHeader(t *testing.T, field, filename, contentType string, content []byte) *multipart.FileHeader {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	h := make(map[string][]string)
	h["Content-Disposition"] = []string{`form-data; name="` + field + `"; filename="` + filename + `"`}
	h["Content-Type"] = []string{contentType}
	part, err := writer.CreatePart(h)
	if err != nil {
		t.Fatalf("CreatePart: %v", err)
	}
	if _, err := part.Write(content); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	if err := req.ParseMultipartForm(1 << 20); err != nil {
		t.Fatalf("ParseMultipartForm: %v", err)
	}
	return req.MultipartForm.File[field][0]
}

func TestDetectImageExtension_ValidTypes(t *testing.T) {
	cases := []struct {
		name        string
		contentType string
		content     []byte
		want        string
	}{
		{"jpeg", "image/jpeg", []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 'J', 'F', 'I', 'F'}, ".jpg"},
		{"png", "image/png", []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A, 0x00, 0x00}, ".png"},
		{"webp", "image/webp", []byte{'R', 'I', 'F', 'F', 0x24, 0x00, 0x00, 0x00, 'W', 'E', 'B', 'P', 'V', 'P', '8', ' '}, ".webp"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fh := makeFileHeader(t, "foto", "photo", tc.contentType, tc.content)
			ext, err := detectImageExtension(fh)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if ext != tc.want {
				t.Fatalf("expected %q, got %q", tc.want, ext)
			}
		})
	}
}

func TestDetectImageExtension_RejectsSpoofedContentType(t *testing.T) {
	fh := makeFileHeader(t, "foto", "photo.jpg", "image/jpeg", []byte("<html><script>alert(1)</script></html>"))
	if _, err := detectImageExtension(fh); err == nil {
		t.Fatal("expected error for HTML disguised as image/jpeg")
	}
}

func TestValidatePDFFile_MagicBytes(t *testing.T) {
	valid := makeFileHeader(t, "file", "mapa.pdf", "application/pdf", []byte("%PDF-1.7\n..."))
	if err := validatePDFFile(valid); err != nil {
		t.Fatalf("expected valid pdf, got error: %v", err)
	}

	fake := makeFileHeader(t, "file", "mapa.pdf", "application/pdf", []byte("<html>not a pdf</html>"))
	if err := validatePDFFile(fake); err == nil {
		t.Fatal("expected error for non-PDF content")
	}

	wrongExt := makeFileHeader(t, "file", "mapa.txt", "text/plain", []byte("%PDF-1.7"))
	if err := validatePDFFile(wrongExt); err == nil {
		t.Fatal("expected error for non-.pdf extension")
	}
}

func TestCasaUploadFoto_RejectsSpoofedImageBeforeService(t *testing.T) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	h := make(map[string][]string)
	h["Content-Disposition"] = []string{`form-data; name="foto"; filename="photo.jpg"`}
	h["Content-Type"] = []string{"image/jpeg"}
	part, _ := writer.CreatePart(h)
	_, _ = part.Write([]byte("<html><script>alert(1)</script></html>"))
	_ = writer.Close()

	app := fiber.New()
	handler := &CasaHandler{}
	app.Post("/casas/:id/foto", handler.UploadFoto)

	req := httptest.NewRequest(http.MethodPost, "/casas/"+uuid.NewString()+"/foto", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("expected 400 for spoofed image, got %d", resp.StatusCode)
	}
}
