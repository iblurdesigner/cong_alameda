package repositories

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"cong-alameda-backend/internal/models"
)

var ErrDiscursoPublicoNotFound = errors.New("discurso publico no encontrado")

type DiscursoPublicoRepository struct {
	db *pgxpool.Pool
}

func NewDiscursoPublicoRepository(db *pgxpool.Pool) *DiscursoPublicoRepository {
	return &DiscursoPublicoRepository{db: db}
}

func (r *DiscursoPublicoRepository) Create(ctx context.Context, d *models.DiscursoPublico) error {
	query := `
		INSERT INTO discursos_publicos (
			id, tipo, fecha, titulo, numero_bosquejo, cancion, orador, congregacion, observaciones
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING created_at, updated_at
	`
	err := r.db.QueryRow(
		ctx,
		query,
		d.ID,
		d.Tipo,
		d.Fecha,
		d.Titulo,
		d.NumeroBosquejo,
		d.Cancion,
		d.Orador,
		d.Congregacion,
		d.Observaciones,
	).Scan(&d.CreatedAt, &d.UpdatedAt)
	if err != nil {
		return fmt.Errorf("insert discurso_publico: %w", err)
	}
	return nil
}

func (r *DiscursoPublicoRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.DiscursoPublico, error) {
	query := `
		SELECT id, tipo, fecha, titulo, numero_bosquejo, cancion, orador, congregacion, observaciones, created_at, updated_at
		FROM discursos_publicos
		WHERE id = $1
	`
	d := &models.DiscursoPublico{}
	err := r.db.QueryRow(ctx, query, id).Scan(
		&d.ID,
		&d.Tipo,
		&d.Fecha,
		&d.Titulo,
		&d.NumeroBosquejo,
		&d.Cancion,
		&d.Orador,
		&d.Congregacion,
		&d.Observaciones,
		&d.CreatedAt,
		&d.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrDiscursoPublicoNotFound
		}
		return nil, fmt.Errorf("get discurso_publico by id: %w", err)
	}
	return d, nil
}

func (r *DiscursoPublicoRepository) List(ctx context.Context, tipo string, search string) ([]*models.DiscursoPublico, error) {
	query := `
		SELECT id, tipo, fecha, titulo, numero_bosquejo, cancion, orador, congregacion, observaciones, created_at, updated_at
		FROM discursos_publicos
		WHERE 1=1
	`
	args := []interface{}{}
	argIdx := 1

	if tipo != "" {
		query += fmt.Sprintf(" AND tipo = $%d", argIdx)
		args = append(args, tipo)
		argIdx++
	}

	if search != "" {
		pattern := "%" + strings.ToLower(search) + "%"
		query += fmt.Sprintf(
			" AND (LOWER(titulo) LIKE $%d OR LOWER(numero_bosquejo) LIKE $%d OR LOWER(cancion) LIKE $%d OR LOWER(orador) LIKE $%d OR LOWER(congregacion) LIKE $%d)",
			argIdx, argIdx, argIdx, argIdx, argIdx,
		)
		args = append(args, pattern)
	}

	query += " ORDER BY fecha DESC, created_at DESC"

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list discursos_publicos: %w", err)
	}
	defer rows.Close()

	result := make([]*models.DiscursoPublico, 0)
	for rows.Next() {
		d := &models.DiscursoPublico{}
		if err := rows.Scan(
			&d.ID,
			&d.Tipo,
			&d.Fecha,
			&d.Titulo,
			&d.NumeroBosquejo,
			&d.Cancion,
			&d.Orador,
			&d.Congregacion,
			&d.Observaciones,
			&d.CreatedAt,
			&d.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan discurso_publico: %w", err)
		}
		result = append(result, d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows discursos_publicos: %w", err)
	}

	return result, nil
}

func (r *DiscursoPublicoRepository) Update(ctx context.Context, d *models.DiscursoPublico) error {
	query := `
		UPDATE discursos_publicos
		SET tipo = $1,
		    fecha = $2,
		    titulo = $3,
		    numero_bosquejo = $4,
		    cancion = $5,
		    orador = $6,
		    congregacion = $7,
		    observaciones = $8,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $9
		RETURNING updated_at
	`
	err := r.db.QueryRow(
		ctx,
		query,
		d.Tipo,
		d.Fecha,
		d.Titulo,
		d.NumeroBosquejo,
		d.Cancion,
		d.Orador,
		d.Congregacion,
		d.Observaciones,
		d.ID,
	).Scan(&d.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrDiscursoPublicoNotFound
		}
		return fmt.Errorf("update discurso_publico: %w", err)
	}
	return nil
}

func (r *DiscursoPublicoRepository) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM discursos_publicos WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete discurso_publico: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrDiscursoPublicoNotFound
	}
	return nil
}
