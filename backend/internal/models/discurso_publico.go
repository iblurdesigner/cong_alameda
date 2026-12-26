package models

import (
	"time"

	"github.com/google/uuid"
)

const (
	TipoDiscursoEntrante = "entrante"
	TipoDiscursoSaliente = "saliente"
)

// DiscursoPublico representa un discurso público de un hermano que viene a la
// congregación (entrante) o que sale a otra congregación (saliente).
type DiscursoPublico struct {
	ID             uuid.UUID `json:"id"`
	Tipo           string    `json:"tipo"`
	Fecha          time.Time `json:"fecha"`
	Titulo         string    `json:"titulo"`
	NumeroBosquejo string    `json:"numero_bosquejo"`
	Cancion        string    `json:"cancion"`
	Orador         string    `json:"orador"`
	Congregacion   string    `json:"congregacion"`
	Observaciones  string    `json:"observaciones"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
