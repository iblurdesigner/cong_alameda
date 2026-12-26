package handlers

import (
	"errors"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"cong-alameda-backend/internal/dto"
	"cong-alameda-backend/internal/repositories"
	"cong-alameda-backend/internal/services"
)

type DiscursoPublicoHandler struct {
	service *services.DiscursoPublicoService
}

func NewDiscursoPublicoHandler(service *services.DiscursoPublicoService) *DiscursoPublicoHandler {
	return &DiscursoPublicoHandler{service: service}
}

// GET /api/discursos-publicos?tipo=entrante|saliente&search=...
func (h *DiscursoPublicoHandler) List(c *fiber.Ctx) error {
	tipo := c.Query("tipo")
	search := c.Query("search")

	items, err := h.service.List(c.Context(), tipo, search)
	if err != nil {
		if errors.Is(err, services.ErrDiscursoValidation) {
			return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
				Error:   "validacion_invalida",
				Message: err.Error(),
			})
		}
		log.Printf("ERROR: List DiscursoPublico: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{Error: "error_interno"})
	}

	return c.JSON(fiber.Map{"data": items})
}

// GET /api/discursos-publicos/:id
func (h *DiscursoPublicoHandler) GetByID(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: "id_invalido"})
	}

	item, err := h.service.GetByID(c.Context(), id)
	if err != nil {
		if errors.Is(err, repositories.ErrDiscursoPublicoNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(dto.ErrorResponse{Error: "no_encontrado"})
		}
		log.Printf("ERROR: GetByID DiscursoPublico: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{Error: "error_interno"})
	}

	return c.JSON(fiber.Map{"data": item})
}

// POST /api/discursos-publicos
func (h *DiscursoPublicoHandler) Create(c *fiber.Ctx) error {
	var req dto.CreateDiscursoPublicoRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: "cuerpo_invalido"})
	}

	item, err := h.service.Create(c.Context(), &req)
	if err != nil {
		if errors.Is(err, services.ErrDiscursoValidation) {
			return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
				Error:   "validacion_invalida",
				Message: err.Error(),
			})
		}
		log.Printf("ERROR: Create DiscursoPublico: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{Error: "error_interno"})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"data": item})
}

// PUT /api/discursos-publicos/:id
func (h *DiscursoPublicoHandler) Update(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: "id_invalido"})
	}

	var req dto.UpdateDiscursoPublicoRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: "cuerpo_invalido"})
	}

	item, err := h.service.Update(c.Context(), id, &req)
	if err != nil {
		if errors.Is(err, services.ErrDiscursoValidation) {
			return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
				Error:   "validacion_invalida",
				Message: err.Error(),
			})
		}
		if errors.Is(err, repositories.ErrDiscursoPublicoNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(dto.ErrorResponse{Error: "no_encontrado"})
		}
		log.Printf("ERROR: Update DiscursoPublico: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{Error: "error_interno"})
	}

	return c.JSON(fiber.Map{"data": item})
}

// DELETE /api/discursos-publicos/:id
func (h *DiscursoPublicoHandler) Delete(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: "id_invalido"})
	}

	if err := h.service.Delete(c.Context(), id); err != nil {
		if errors.Is(err, repositories.ErrDiscursoPublicoNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(dto.ErrorResponse{Error: "no_encontrado"})
		}
		log.Printf("ERROR: Delete DiscursoPublico: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{Error: "error_interno"})
	}

	return c.JSON(fiber.Map{"message": "eliminado"})
}
