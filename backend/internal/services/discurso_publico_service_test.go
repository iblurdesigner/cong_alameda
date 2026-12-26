package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"cong-alameda-backend/internal/dto"
	"cong-alameda-backend/internal/models"
)

type mockDiscursoPublicoRepo struct {
	items map[uuid.UUID]*models.DiscursoPublico
}

func newMockDiscursoPublicoRepo() *mockDiscursoPublicoRepo {
	return &mockDiscursoPublicoRepo{items: make(map[uuid.UUID]*models.DiscursoPublico)}
}

func (m *mockDiscursoPublicoRepo) Create(_ context.Context, d *models.DiscursoPublico) error {
	now := time.Now().UTC()
	d.CreatedAt = now
	d.UpdatedAt = now
	cp := *d
	m.items[d.ID] = &cp
	return nil
}

func (m *mockDiscursoPublicoRepo) GetByID(_ context.Context, id uuid.UUID) (*models.DiscursoPublico, error) {
	item, ok := m.items[id]
	if !ok {
		return nil, errors.New("not found")
	}
	cp := *item
	return &cp, nil
}

func (m *mockDiscursoPublicoRepo) List(_ context.Context, tipo string, _ string) ([]*models.DiscursoPublico, error) {
	out := make([]*models.DiscursoPublico, 0)
	for _, item := range m.items {
		if tipo != "" && item.Tipo != tipo {
			continue
		}
		cp := *item
		out = append(out, &cp)
	}
	return out, nil
}

func (m *mockDiscursoPublicoRepo) Update(_ context.Context, d *models.DiscursoPublico) error {
	if _, ok := m.items[d.ID]; !ok {
		return errors.New("not found")
	}
	d.UpdatedAt = time.Now().UTC()
	cp := *d
	m.items[d.ID] = &cp
	return nil
}

func (m *mockDiscursoPublicoRepo) Delete(_ context.Context, id uuid.UUID) error {
	if _, ok := m.items[id]; !ok {
		return errors.New("not found")
	}
	delete(m.items, id)
	return nil
}

func TestDiscursoPublicoService_Create(t *testing.T) {
	tests := []struct {
		name    string
		req     dto.CreateDiscursoPublicoRequest
		wantErr bool
	}{
		{
			name: "creates entrante talk with all fields",
			req: dto.CreateDiscursoPublicoRequest{
				Tipo:           "entrante",
				Fecha:          "2026-12-27",
				Titulo:         "Mantenga firme su esperanza",
				NumeroBosquejo: "142",
				Cancion:        "45",
				Orador:         "Juan Pérez",
				Congregacion:   "Norte",
			},
			wantErr: false,
		},
		{
			name: "creates saliente talk with required fields and normalizes tipo",
			req: dto.CreateDiscursoPublicoRequest{
				Tipo:           " SALIENTE ",
				Fecha:          "2027-01-03",
				Titulo:         "La paz verdadera",
				NumeroBosquejo: " 18 ",
				Cancion:        " 102 ",
			},
			wantErr: false,
		},
		{
			name: "rejects invalid tipo",
			req: dto.CreateDiscursoPublicoRequest{
				Tipo:   "local",
				Fecha:  "2026-12-27",
				Titulo: "Test",
			},
			wantErr: true,
		},
		{
			name: "rejects invalid date format",
			req: dto.CreateDiscursoPublicoRequest{
				Tipo:   "entrante",
				Fecha:  "27/12/2026",
				Titulo: "Test",
			},
			wantErr: true,
		},
		{
			name: "rejects empty titulo",
			req: dto.CreateDiscursoPublicoRequest{
				Tipo:   "entrante",
				Fecha:  "2026-12-27",
				Titulo: "   ",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewDiscursoPublicoService(newMockDiscursoPublicoRepo())
			got, err := svc.Create(context.Background(), &tt.req)
			if tt.wantErr {
				if !errors.Is(err, ErrDiscursoValidation) {
					t.Fatalf("expected ErrDiscursoValidation, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.ID == uuid.Nil {
				t.Fatal("expected generated UUID")
			}
			if got.Fecha != tt.req.Fecha {
				t.Fatalf("expected fecha %q, got %q", tt.req.Fecha, got.Fecha)
			}
			if got.NumeroBosquejo == "" && tt.req.NumeroBosquejo != "" {
				t.Fatal("expected numero_bosquejo to be persisted")
			}
		})
	}
}

func TestDiscursoPublicoService_ListAndUpdate(t *testing.T) {
	repo := newMockDiscursoPublicoRepo()
	svc := NewDiscursoPublicoService(repo)

	created, err := svc.Create(context.Background(), &dto.CreateDiscursoPublicoRequest{
		Tipo:           "entrante",
		Fecha:          "2026-12-27",
		Titulo:         "Título inicial",
		NumeroBosquejo: "12",
		Cancion:        "30",
	})
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	if _, err := svc.List(context.Background(), "invalido", ""); !errors.Is(err, ErrDiscursoValidation) {
		t.Fatalf("expected validation error for invalid tipo filter, got %v", err)
	}

	list, err := svc.List(context.Background(), "entrante", "")
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 entrante talk, got %d", len(list))
	}

	newTipo := "saliente"
	newCancion := "88"
	updated, err := svc.Update(context.Background(), created.ID, &dto.UpdateDiscursoPublicoRequest{
		Tipo:    &newTipo,
		Cancion: &newCancion,
	})
	if err != nil {
		t.Fatalf("update failed: %v", err)
	}
	if updated.Tipo != "saliente" || updated.Cancion != "88" || updated.Titulo != "Título inicial" {
		t.Fatalf("unexpected updated fields: %+v", updated)
	}
}
