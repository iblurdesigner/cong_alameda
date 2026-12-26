package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"cong-alameda-backend/internal/models"
	"cong-alameda-backend/internal/repositories"
	"cong-alameda-backend/internal/services"
)

type stubDiscursoRepo struct {
	items map[uuid.UUID]*models.DiscursoPublico
}

func (s *stubDiscursoRepo) Create(_ context.Context, d *models.DiscursoPublico) error {
	d.CreatedAt = time.Now().UTC()
	d.UpdatedAt = d.CreatedAt
	cp := *d
	s.items[d.ID] = &cp
	return nil
}

func (s *stubDiscursoRepo) GetByID(_ context.Context, id uuid.UUID) (*models.DiscursoPublico, error) {
	item, ok := s.items[id]
	if !ok {
		return nil, repositories.ErrDiscursoPublicoNotFound
	}
	cp := *item
	return &cp, nil
}

func (s *stubDiscursoRepo) List(_ context.Context, tipo string, _ string) ([]*models.DiscursoPublico, error) {
	res := make([]*models.DiscursoPublico, 0)
	for _, item := range s.items {
		if tipo == "" || item.Tipo == tipo {
			cp := *item
			res = append(res, &cp)
		}
	}
	return res, nil
}

func (s *stubDiscursoRepo) Update(_ context.Context, d *models.DiscursoPublico) error {
	if _, ok := s.items[d.ID]; !ok {
		return repositories.ErrDiscursoPublicoNotFound
	}
	cp := *d
	s.items[d.ID] = &cp
	return nil
}

func (s *stubDiscursoRepo) Delete(_ context.Context, id uuid.UUID) error {
	if _, ok := s.items[id]; !ok {
		return repositories.ErrDiscursoPublicoNotFound
	}
	delete(s.items, id)
	return nil
}

func TestDiscursoPublicoHandler_CRUD(t *testing.T) {
	repo := &stubDiscursoRepo{items: make(map[uuid.UUID]*models.DiscursoPublico)}
	svc := services.NewDiscursoPublicoService(repo)
	h := NewDiscursoPublicoHandler(svc)

	app := fiber.New()
	app.Get("/discursos-publicos", h.List)
	app.Get("/discursos-publicos/:id", h.GetByID)
	app.Post("/discursos-publicos", h.Create)
	app.Put("/discursos-publicos/:id", h.Update)
	app.Delete("/discursos-publicos/:id", h.Delete)

	payload := map[string]string{
		"tipo":            "entrante",
		"fecha":           "2026-12-27",
		"titulo":          "Cómo afrontar el futuro con confianza",
		"numero_bosquejo": "75",
		"cancion":         "54",
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/discursos-publicos", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("POST failed: %v", err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}

	var created struct {
		Data struct {
			ID             string `json:"id"`
			Tipo           string `json:"tipo"`
			NumeroBosquejo string `json:"numero_bosquejo"`
			Cancion        string `json:"cancion"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if created.Data.ID == "" || created.Data.NumeroBosquejo != "75" || created.Data.Cancion != "54" {
		t.Fatalf("unexpected created payload: %+v", created.Data)
	}

	// Bad filter returns 400
	badReq := httptest.NewRequest(http.MethodGet, "/discursos-publicos?tipo=desconocido", nil)
	badResp, err := app.Test(badReq)
	if err != nil {
		t.Fatalf("GET bad filter failed: %v", err)
	}
	if badResp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", badResp.StatusCode)
	}

	// Missing ID returns 404
	notFoundReq := httptest.NewRequest(http.MethodDelete, "/discursos-publicos/"+uuid.NewString(), nil)
	notFoundResp, err := app.Test(notFoundReq)
	if err != nil {
		t.Fatalf("DELETE missing failed: %v", err)
	}
	if notFoundResp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", notFoundResp.StatusCode)
	}
}
