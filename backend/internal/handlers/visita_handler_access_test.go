package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"cong-alameda-backend/internal/dto"
	"cong-alameda-backend/internal/models"
	"cong-alameda-backend/internal/services"
)

type mockVisitaServiceForAccess struct {
	listResult   []*models.Visita
	listTotal    int
	detail       *models.VisitaDetail
	own          []*models.Visita
	listCalled   bool
	ownCalled    bool
	ownRequestID uuid.UUID
}

func (m *mockVisitaServiceForAccess) List(ctx context.Context, casaID *uuid.UUID, estado string, page, limit int) ([]*models.Visita, int, error) {
	m.listCalled = true
	return m.listResult, m.listTotal, nil
}

func (m *mockVisitaServiceForAccess) GetDetail(ctx context.Context, id uuid.UUID) (*models.VisitaDetail, error) {
	return m.detail, nil
}

func (m *mockVisitaServiceForAccess) GetVisitasPorVisitante(ctx context.Context, visitanteID uuid.UUID) ([]*models.Visita, error) {
	m.ownCalled = true
	m.ownRequestID = visitanteID
	return m.own, nil
}

func (m *mockVisitaServiceForAccess) Create(ctx context.Context, visita *models.Visita) (*models.Visita, error) {
	return visita, nil
}

func (m *mockVisitaServiceForAccess) Update(ctx context.Context, id uuid.UUID, updates map[string]interface{}) (*models.Visita, error) {
	return nil, nil
}

func (m *mockVisitaServiceForAccess) Delete(ctx context.Context, id uuid.UUID) error {
	return nil
}

func (m *mockVisitaServiceForAccess) GetStats(ctx context.Context) (*services.VisitaStats, error) {
	return &services.VisitaStats{}, nil
}

type mockCasaServiceForAccess struct{}

func (m *mockCasaServiceForAccess) GetByID(ctx context.Context, id uuid.UUID) (*models.Casa, error) {
	return nil, nil
}

type mockUserServiceForAccess struct{}

func (m *mockUserServiceForAccess) GetByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	return nil, nil
}

func setupVisitaAccessApp(svc *mockVisitaServiceForAccess) *fiber.App {
	app := fiber.New()
	h := NewVisitaHandler(svc, &mockCasaServiceForAccess{}, &mockUserServiceForAccess{})
	// Simulates the locals injected by Authenticate middleware.
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("user_id", c.Get("X-Test-User-ID"))
		c.Locals("user_rol", c.Get("X-Test-Rol"))
		return c.Next()
	})
	app.Get("/visitas", h.List)
	app.Get("/visitas/:id", h.GetByID)
	return app
}

func newAccessReq(method, path, rol, userID string) *http.Request {
	req := httptest.NewRequest(method, path, nil)
	req.Header.Set("X-Test-Rol", rol)
	req.Header.Set("X-Test-User-ID", userID)
	return req
}

func TestVisitaHandler_List_VisitanteSeesOnlyOwnVisitas(t *testing.T) {
	myID := uuid.New()
	otherID := uuid.New()

	ownVisita := &models.Visita{
		ID:              uuid.New(),
		CasaID:          uuid.New(),
		FechaProgramada: time.Now(),
		Visitante1ID:    myID,
		Visitante2ID:    otherID,
		Estado:          models.VisitaEstadoProgramada,
	}
	otherVisita := &models.Visita{
		ID:              uuid.New(),
		CasaID:          uuid.New(),
		FechaProgramada: time.Now(),
		Visitante1ID:    otherID,
		Visitante2ID:    uuid.New(),
		Estado:          models.VisitaEstadoProgramada,
	}

	svc := &mockVisitaServiceForAccess{
		listResult: []*models.Visita{ownVisita, otherVisita},
		listTotal:  2,
		own:        []*models.Visita{ownVisita},
	}
	app := setupVisitaAccessApp(svc)

	resp, err := app.Test(newAccessReq(fiber.MethodGet, "/visitas", "VISITANTE", myID.String()))
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	if !svc.ownCalled || svc.ownRequestID != myID {
		t.Fatalf("expected own-visitas query for %s, got called=%v id=%s", myID, svc.ownCalled, svc.ownRequestID)
	}
	if svc.listCalled {
		t.Error("VISITANTE must not hit the unscoped List")
	}

	var body dto.VisitaListResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(body.Data) != 1 || body.Total != 1 {
		t.Fatalf("expected only own visita, got len=%d total=%d", len(body.Data), body.Total)
	}
	if body.Data[0].ID != ownVisita.ID {
		t.Errorf("expected own visita ID %s, got %s", ownVisita.ID, body.Data[0].ID)
	}
}

func TestVisitaHandler_List_HigherRoleSeesAll(t *testing.T) {
	svc := &mockVisitaServiceForAccess{
		listResult: []*models.Visita{
			{ID: uuid.New(), CasaID: uuid.New(), FechaProgramada: time.Now(), Visitante1ID: uuid.New(), Visitante2ID: uuid.New(), Estado: models.VisitaEstadoProgramada},
			{ID: uuid.New(), CasaID: uuid.New(), FechaProgramada: time.Now(), Visitante1ID: uuid.New(), Visitante2ID: uuid.New(), Estado: models.VisitaEstadoProgramada},
		},
		listTotal: 2,
	}
	app := setupVisitaAccessApp(svc)

	resp, err := app.Test(newAccessReq(fiber.MethodGet, "/visitas", "ANCIANO", uuid.New().String()))
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	if !svc.listCalled {
		t.Error("ANCIANO should hit the unscoped List")
	}
	if svc.ownCalled {
		t.Error("ANCIANO must not hit own-visitas query")
	}

	var body dto.VisitaListResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(body.Data) != 2 || body.Total != 2 {
		t.Fatalf("expected 2 visitas, got len=%d total=%d", len(body.Data), body.Total)
	}
}

func TestVisitaHandler_GetByID_VisitanteCannotSeeOthers(t *testing.T) {
	myID := uuid.New()
	otherID := uuid.New()
	visita := models.Visita{
		ID:           uuid.New(),
		CasaID:       uuid.New(),
		Visitante1ID: otherID,
		Visitante2ID: uuid.New(),
		Estado:       models.VisitaEstadoProgramada,
	}
	svc := &mockVisitaServiceForAccess{detail: &models.VisitaDetail{Visita: visita}}
	app := setupVisitaAccessApp(svc)

	resp, err := app.Test(newAccessReq(fiber.MethodGet, "/visitas/"+visita.ID.String(), "VISITANTE", myID.String()))
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusForbidden {
		t.Fatalf("VISITANTE accessing someone else's visita should get 403, got %d", resp.StatusCode)
	}
}

func TestVisitaHandler_GetByID_VisitanteCanSeeOwn(t *testing.T) {
	myID := uuid.New()
	visita := models.Visita{
		ID:           uuid.New(),
		CasaID:       uuid.New(),
		Visitante1ID: uuid.New(),
		Visitante2ID: myID,
		Estado:       models.VisitaEstadoProgramada,
	}
	svc := &mockVisitaServiceForAccess{detail: &models.VisitaDetail{Visita: visita}}
	app := setupVisitaAccessApp(svc)

	resp, err := app.Test(newAccessReq(fiber.MethodGet, "/visitas/"+visita.ID.String(), "VISITANTE", myID.String()))
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("VISITANTE accessing own visita (visitante 2) should get 200, got %d", resp.StatusCode)
	}
}

func TestVisitaHandler_GetByID_HigherRoleUnaffected(t *testing.T) {
	visita := models.Visita{
		ID:           uuid.New(),
		CasaID:       uuid.New(),
		Visitante1ID: uuid.New(),
		Visitante2ID: uuid.New(),
		Estado:       models.VisitaEstadoProgramada,
	}
	svc := &mockVisitaServiceForAccess{detail: &models.VisitaDetail{Visita: visita}}
	app := setupVisitaAccessApp(svc)

	resp, err := app.Test(newAccessReq(fiber.MethodGet, "/visitas/"+visita.ID.String(), "ANCIANO", uuid.New().String()))
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("ANCIANO should get 200 on any visita, got %d", resp.StatusCode)
	}
}
