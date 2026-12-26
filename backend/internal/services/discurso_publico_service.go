package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"cong-alameda-backend/internal/dto"
	"cong-alameda-backend/internal/models"
)

var (
	ErrDiscursoValidation = errors.New("error de validacion de discurso publico")
)

type DiscursoPublicoRepo interface {
	Create(ctx context.Context, d *models.DiscursoPublico) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.DiscursoPublico, error)
	List(ctx context.Context, tipo string, search string) ([]*models.DiscursoPublico, error)
	Update(ctx context.Context, d *models.DiscursoPublico) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type DiscursoPublicoService struct {
	repo DiscursoPublicoRepo
}

func NewDiscursoPublicoService(repo DiscursoPublicoRepo) *DiscursoPublicoService {
	return &DiscursoPublicoService{repo: repo}
}

func isValidTipoDiscurso(tipo string) bool {
	return tipo == models.TipoDiscursoEntrante || tipo == models.TipoDiscursoSaliente
}

func parseFechaDiscurso(raw string) (time.Time, error) {
	fechaStr := strings.TrimSpace(raw)
	if fechaStr == "" {
		return time.Time{}, fmt.Errorf("%w: la fecha del discurso es obligatoria", ErrDiscursoValidation)
	}
	parsed, err := time.Parse("2006-01-02", fechaStr)
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: la fecha debe tener formato YYYY-MM-DD", ErrDiscursoValidation)
	}
	return parsed, nil
}

func (s *DiscursoPublicoService) Create(ctx context.Context, req *dto.CreateDiscursoPublicoRequest) (*dto.DiscursoPublicoResponse, error) {
	tipo := strings.ToLower(strings.TrimSpace(req.Tipo))
	if !isValidTipoDiscurso(tipo) {
		return nil, fmt.Errorf("%w: el tipo debe ser 'entrante' o 'saliente'", ErrDiscursoValidation)
	}

	fecha, err := parseFechaDiscurso(req.Fecha)
	if err != nil {
		return nil, err
	}

	titulo := strings.TrimSpace(req.Titulo)
	if titulo == "" {
		return nil, fmt.Errorf("%w: el titulo del discurso es obligatorio", ErrDiscursoValidation)
	}

	d := &models.DiscursoPublico{
		ID:             uuid.New(),
		Tipo:           tipo,
		Fecha:          fecha,
		Titulo:         titulo,
		NumeroBosquejo: strings.TrimSpace(req.NumeroBosquejo),
		Cancion:        strings.TrimSpace(req.Cancion),
		Orador:         strings.TrimSpace(req.Orador),
		Congregacion:   strings.TrimSpace(req.Congregacion),
		Observaciones:  strings.TrimSpace(req.Observaciones),
	}

	if err := s.repo.Create(ctx, d); err != nil {
		return nil, fmt.Errorf("create discurso publico: %w", err)
	}

	return toDiscursoPublicoResponse(d), nil
}

func (s *DiscursoPublicoService) GetByID(ctx context.Context, id uuid.UUID) (*dto.DiscursoPublicoResponse, error) {
	d, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return toDiscursoPublicoResponse(d), nil
}

func (s *DiscursoPublicoService) List(ctx context.Context, tipo string, search string) ([]*dto.DiscursoPublicoResponse, error) {
	normalizedTipo := strings.ToLower(strings.TrimSpace(tipo))
	if normalizedTipo != "" && !isValidTipoDiscurso(normalizedTipo) {
		return nil, fmt.Errorf("%w: el tipo de filtro debe ser 'entrante' o 'saliente'", ErrDiscursoValidation)
	}

	items, err := s.repo.List(ctx, normalizedTipo, strings.TrimSpace(search))
	if err != nil {
		return nil, err
	}

	resp := make([]*dto.DiscursoPublicoResponse, 0, len(items))
	for _, item := range items {
		resp = append(resp, toDiscursoPublicoResponse(item))
	}
	return resp, nil
}

func (s *DiscursoPublicoService) Update(ctx context.Context, id uuid.UUID, req *dto.UpdateDiscursoPublicoRequest) (*dto.DiscursoPublicoResponse, error) {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Tipo != nil {
		tipo := strings.ToLower(strings.TrimSpace(*req.Tipo))
		if !isValidTipoDiscurso(tipo) {
			return nil, fmt.Errorf("%w: el tipo debe ser 'entrante' o 'saliente'", ErrDiscursoValidation)
		}
		existing.Tipo = tipo
	}

	if req.Fecha != nil {
		fecha, err := parseFechaDiscurso(*req.Fecha)
		if err != nil {
			return nil, err
		}
		existing.Fecha = fecha
	}

	if req.Titulo != nil {
		titulo := strings.TrimSpace(*req.Titulo)
		if titulo == "" {
			return nil, fmt.Errorf("%w: el titulo del discurso es obligatorio", ErrDiscursoValidation)
		}
		existing.Titulo = titulo
	}

	if req.NumeroBosquejo != nil {
		existing.NumeroBosquejo = strings.TrimSpace(*req.NumeroBosquejo)
	}
	if req.Cancion != nil {
		existing.Cancion = strings.TrimSpace(*req.Cancion)
	}
	if req.Orador != nil {
		existing.Orador = strings.TrimSpace(*req.Orador)
	}
	if req.Congregacion != nil {
		existing.Congregacion = strings.TrimSpace(*req.Congregacion)
	}
	if req.Observaciones != nil {
		existing.Observaciones = strings.TrimSpace(*req.Observaciones)
	}

	if err := s.repo.Update(ctx, existing); err != nil {
		return nil, err
	}

	return toDiscursoPublicoResponse(existing), nil
}

func (s *DiscursoPublicoService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

func toDiscursoPublicoResponse(d *models.DiscursoPublico) *dto.DiscursoPublicoResponse {
	return &dto.DiscursoPublicoResponse{
		ID:             d.ID,
		Tipo:           d.Tipo,
		Fecha:          d.Fecha.Format("2006-01-02"),
		Titulo:         d.Titulo,
		NumeroBosquejo: d.NumeroBosquejo,
		Cancion:        d.Cancion,
		Orador:         d.Orador,
		Congregacion:   d.Congregacion,
		Observaciones:  d.Observaciones,
		CreatedAt:      d.CreatedAt.Format(time.RFC3339),
		UpdatedAt:      d.UpdatedAt.Format(time.RFC3339),
	}
}
