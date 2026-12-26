package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestProtectedUploadHandler(t *testing.T) {
	dir := t.TempDir()
	casaDir := filepath.Join(dir, "casas")
	if err := os.MkdirAll(casaDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	filePath := filepath.Join(casaDir, "photo.png")
	if err := os.WriteFile(filePath, []byte("png-data"), 0o644); err != nil {
		t.Fatalf("writeFile: %v", err)
	}

	outsideDir := t.TempDir()
	outsideFile := filepath.Join(outsideDir, "secret.txt")
	if err := os.WriteFile(outsideFile, []byte("secret"), 0o644); err != nil {
		t.Fatalf("write outside file: %v", err)
	}
	if err := os.Symlink(outsideFile, filepath.Join(casaDir, "escape.png")); err != nil {
		t.Fatalf("symlink: %v", err)
	}

	app := fiber.New()
	app.Get("/uploads/*", newProtectedUploadHandler(dir))

	tests := []struct {
		name         string
		path         string
		wantStatus   int
		wantCacheHdr string
	}{
		{
			name:         "serves existing file inside upload dir",
			path:         "/uploads/casas/photo.png",
			wantStatus:   fiber.StatusOK,
			wantCacheHdr: "private, max-age=300",
		},
		{
			name:       "blocks path traversal",
			path:       "/uploads/../secret.txt",
			wantStatus: fiber.StatusForbidden,
		},
		{
			name:       "blocks encoded traversal",
			path:       "/uploads/casas/../../secret.txt",
			wantStatus: fiber.StatusForbidden,
		},
		{
			name:       "blocks symlink escaping upload dir",
			path:       "/uploads/casas/escape.png",
			wantStatus: fiber.StatusForbidden,
		},
		{
			name:       "blocks directory listing",
			path:       "/uploads/casas",
			wantStatus: fiber.StatusForbidden,
		},
		{
			name:       "returns 404 for missing file",
			path:       "/uploads/casas/missing.png",
			wantStatus: fiber.StatusNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(fiber.MethodGet, tc.path, nil)
			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("app.Test: %v", err)
			}
			if resp.StatusCode != tc.wantStatus {
				t.Fatalf("status=%d want=%d", resp.StatusCode, tc.wantStatus)
			}
			if tc.wantCacheHdr != "" {
				if got := resp.Header.Get("Cache-Control"); got != tc.wantCacheHdr {
					t.Fatalf("Cache-Control=%q want=%q", got, tc.wantCacheHdr)
				}
				if got := resp.Header.Get("X-Content-Type-Options"); got != "nosniff" {
					t.Fatalf("X-Content-Type-Options=%q want=nosniff", got)
				}
			}
		})
	}
}
