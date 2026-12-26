package dto

import "github.com/google/uuid"

type CreateDiscursoPublicoRequest struct {
	Tipo           string `json:"tipo"`
	Fecha          string `json:"fecha"` // YYYY-MM-DD
	Titulo         string `json:"titulo"`
	NumeroBosquejo string `json:"numero_bosquejo"`
	Cancion        string `json:"cancion"`
	Orador         string `json:"orador"`
	Congregacion   string `json:"congregacion"`
	Observaciones  string `json:"observaciones"`
}

type UpdateDiscursoPublicoRequest struct {
	Tipo           *string `json:"tipo"`
	Fecha          *string `json:"fecha"` // YYYY-MM-DD
	Titulo         *string `json:"titulo"`
	NumeroBosquejo *string `json:"numero_bosquejo"`
	Cancion        *string `json:"cancion"`
	Orador         *string `json:"orador"`
	Congregacion   *string `json:"congregacion"`
	Observaciones  *string `json:"observaciones"`
}

type DiscursoPublicoResponse struct {
	ID             uuid.UUID `json:"id"`
	Tipo           string    `json:"tipo"`
	Fecha          string    `json:"fecha"` // YYYY-MM-DD
	Titulo         string    `json:"titulo"`
	NumeroBosquejo string    `json:"numero_bosquejo"`
	Cancion        string    `json:"cancion"`
	Orador         string    `json:"orador"`
	Congregacion   string    `json:"congregacion"`
	Observaciones  string    `json:"observaciones"`
	CreatedAt      string    `json:"created_at"`
	UpdatedAt      string    `json:"updated_at"`
}
