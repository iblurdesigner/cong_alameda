package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"cong-alameda-backend/internal/models"
)

type fakeTerritorioService struct {
	uploadErr error
	uploaded  bool
}

func (f *fakeTerritorioService) ListByGrupo(_ context.Context, _ *uuid.UUID) ([]*models.Territorio, error) {
	return nil, nil
}

func (f *fakeTerritorioService) Upload(_ context.Context, _ uuid.UUID, _ string, _ io.Reader, _ int64, _ string) (*models.Territorio, error) {
	f.uploaded = true
	if f.uploadErr != nil {
		return nil, f.uploadErr
	}
	return &models.Territorio{ID: uuid.New()}, nil
}

func (f *fakeTerritorioService) GetByID(_ context.Context, _ uuid.UUID) (*models.Territorio, error) {
	return nil, errors.New("not found")
}

func (f *fakeTerritorioService) Delete(_ context.Context, _ uuid.UUID) error {
	return nil
}

func newTerritorioUploadRequest(t *testing.T, fileContent []byte) *http.Request {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "mapa.pdf")
	if err != nil {
		t.Fatalf("CreateFormFile: %v", err)
	}
	if _, err := part.Write(fileContent); err != nil {
		t.Fatalf("write file: %v", err)
	}
	if err := writer.WriteField("grupo_id", uuid.NewString()); err != nil {
		t.Fatalf("grupo_id: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/upload", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	return req
}

func TestTerritorioUpload_DoesNotLeakInternalError(t *testing.T) {
	svc := &fakeTerritorioService{uploadErr: errors.New("pq: relation does not exist")}
	app := fiber.New()
	h := NewTerritorioHandler(svc)
	app.Post("/upload", h.Upload)

	resp, err := app.Test(newTerritorioUploadRequest(t, []byte("%PDF-1.4 test")))
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	raw, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != fiber.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", resp.StatusCode)
	}
	if strings.Contains(string(raw), "pq:") {
		t.Fatalf("response leaks internal error: %s", string(raw))
	}
	var errResp map[string]interface{}
	if err := json.Unmarshal(raw, &errResp); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if errResp["error"] != "internal_error" {
		t.Fatalf("expected internal_error, got %v", errResp["error"])
	}
}
