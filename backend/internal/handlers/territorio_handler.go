package handlers

import (
	"context"
	"fmt"
	"io"
	"log"
	"mime"
	"os"
	"path/filepath"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"cong-alameda-backend/internal/dto"
	"cong-alameda-backend/internal/models"
	"cong-alameda-backend/internal/repositories"
)

// territorioServiceAPI is the subset of *services.TerritorioService used by TerritorioHandler.
type territorioServiceAPI interface {
	ListByGrupo(ctx context.Context, grupoID *uuid.UUID) ([]*models.Territorio, error)
	Upload(ctx context.Context, grupoID uuid.UUID, filename string, fileReader io.Reader, size int64, subidoPor string) (*models.Territorio, error)
	GetByID(ctx context.Context, id uuid.UUID) (*models.Territorio, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type TerritorioHandler struct {
	territorioService territorioServiceAPI
}

func NewTerritorioHandler(territorioService territorioServiceAPI) *TerritorioHandler {
	return &TerritorioHandler{territorioService: territorioService}
}

func (h *TerritorioHandler) List(c *fiber.Ctx) error {
	var grupoID *uuid.UUID
	if gid := c.Query("grupo_id"); gid != "" {
		id, err := uuid.Parse(gid)
		if err == nil {
			grupoID = &id
		}
	}

	territorios, err := h.territorioService.ListByGrupo(c.Context(), grupoID)
	if err != nil {
		return c.Status(500).JSON(dto.ErrorResponse{Error: "internal_error"})
	}

	return c.JSON(fiber.Map{"data": territorios})
}

func (h *TerritorioHandler) Upload(c *fiber.Ctx) error {
	file, err := c.FormFile("file")
	if err != nil {
		return c.Status(400).JSON(dto.ErrorResponse{Error: "No se proporcionó archivo"})
	}

	if err := validatePDFFile(file); err != nil {
		return c.Status(400).JSON(dto.ErrorResponse{Error: "Solo se permiten archivos PDF válidos"})
	}

	grupoIDStr := c.FormValue("grupo_id")
	grupoID, err := uuid.Parse(grupoIDStr)
	if err != nil {
		return c.Status(400).JSON(dto.ErrorResponse{Error: "grupo_id inválido"})
	}

	nombre := c.FormValue("nombre", file.Filename)
	subidoPor := c.FormValue("subido_por", "Usuario")

	// Open the file
	f, err := file.Open()
	if err != nil {
		return c.Status(500).JSON(dto.ErrorResponse{Error: "Error al leer archivo"})
	}
	defer f.Close()

	territorio, err := h.territorioService.Upload(c.Context(), grupoID, nombre, f, file.Size, subidoPor)
	if err != nil {
		log.Printf("Error uploading territorio: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{
			Error:   "internal_error",
			Message: "Error al subir el territorio",
		})
	}

	return c.Status(201).JSON(territorio)
}

func (h *TerritorioHandler) Download(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		fmt.Printf("[DOWNLOAD] Invalid ID format: %s, error: %v\n", idStr, err)
		return c.Status(400).JSON(dto.ErrorResponse{Error: "invalid_id"})
	}

	fmt.Printf("[DOWNLOAD] Looking for territorio ID: %s\n", id)

	territorio, err := h.territorioService.GetByID(c.Context(), id)
	if err != nil {
		if err == repositories.ErrTerritorioNotFound {
			fmt.Printf("[DOWNLOAD] Territorio not found in DB: %s\n", id)
			return c.Status(404).JSON(dto.ErrorResponse{Error: "not_found"})
		}
		fmt.Printf("[DOWNLOAD] Error getting territorio: %v\n", err)
		return c.Status(500).JSON(dto.ErrorResponse{Error: "internal_error"})
	}

	fmt.Printf("[DOWNLOAD] Found territorio: %s, archivo_pdf: %s\n", territorio.Nombre, territorio.ArchivoPDF)

	// Check if file exists
	if _, err := os.Stat(territorio.ArchivoPDF); os.IsNotExist(err) {
		fmt.Printf("[DOWNLOAD] Archivo no encontrado en disco: %s\n", territorio.ArchivoPDF)
		return c.Status(404).JSON(dto.ErrorResponse{Error: "Archivo no encontrado en el servidor"})
	}

	fmt.Printf("[DOWNLOAD] Archivo encontrado, proceder a descargar: %s\n", territorio.ArchivoPDF)
	return c.Download(territorio.ArchivoPDF, territorio.NombreOriginal)
}

func (h *TerritorioHandler) Delete(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(dto.ErrorResponse{Error: "invalid_id"})
	}

	if err := h.territorioService.Delete(c.Context(), id); err != nil {
		if err == repositories.ErrTerritorioNotFound {
			return c.Status(404).JSON(dto.ErrorResponse{Error: "not_found"})
		}
		return c.Status(500).JSON(dto.ErrorResponse{Error: "internal_error"})
	}

	return c.SendStatus(204)
}

func (h *TerritorioHandler) GetByID(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(dto.ErrorResponse{Error: "invalid_id"})
	}

	territorio, err := h.territorioService.GetByID(c.Context(), id)
	if err != nil {
		if err == repositories.ErrTerritorioNotFound {
			return c.Status(404).JSON(dto.ErrorResponse{Error: "not_found"})
		}
		return c.Status(500).JSON(dto.ErrorResponse{Error: "internal_error"})
	}

	return c.JSON(territorio)
}

// Preview returns the PDF file to be displayed in the browser
func (h *TerritorioHandler) Preview(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: "invalid_id"})
	}

	territorio, err := h.territorioService.GetByID(c.Context(), id)
	if err != nil {
		if err == repositories.ErrTerritorioNotFound {
			return c.Status(fiber.StatusNotFound).JSON(dto.ErrorResponse{Error: "not_found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{Error: "internal_error"})
	}

	// Debug: print current working directory
	if cwd, err := os.Getwd(); err == nil {
		fmt.Printf("[PREVIEW] Current working dir: %s\n", cwd)
	}

	// Debug: list all possible locations
	locations := []string{
		territorio.ArchivoPDF,
		"./uploads/territorios",
		"/app/uploads/territorios",
		"./" + territorio.ArchivoPDF,
	}

	for _, loc := range locations {
		if info, err := os.Stat(loc); err == nil {
			fmt.Printf("[PREVIEW] Found at %s (isDir: %v, size: %d)\n", loc, info.IsDir(), info.Size())
		}
	}

	// Check if file exists (reject missing files without unsafe glob fallback)
	info, err := os.Stat(territorio.ArchivoPDF)
	if err != nil {
		if os.IsNotExist(err) {
			log.Printf("[PREVIEW] Archivo no encontrado: %s", territorio.ArchivoPDF)
			return c.Status(fiber.StatusNotFound).JSON(dto.ErrorResponse{Error: "Archivo no encontrado en el servidor"})
		}
		log.Printf("[PREVIEW] Error accessing file %s: %v", territorio.ArchivoPDF, err)
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{Error: "Error al acceder al archivo"})
	}

	// Set safe headers for PDF display
	safeName := filepath.Base(territorio.NombreOriginal)
	if disposition := mime.FormatMediaType("inline", map[string]string{"filename": safeName}); disposition != "" {
		c.Set("Content-Disposition", disposition)
	} else {
		c.Set("Content-Disposition", "inline")
	}
	c.Set("Content-Type", "application/pdf")
	c.Set("Content-Length", fmt.Sprintf("%d", info.Size()))
	c.Set("Cache-Control", "private, max-age=300")
	c.Set("X-Content-Type-Options", "nosniff")

	return c.SendFile(territorio.ArchivoPDF)
}
