package handlers

import (
	"context"
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"cong-alameda-backend/internal/dto"
	"cong-alameda-backend/internal/models"
	"cong-alameda-backend/internal/repositories"
	"cong-alameda-backend/internal/services"
)

type UserHandler struct {
	userService userHandlerUserService
}

type userHandlerUserService interface {
	List(ctx context.Context, rol *models.Rol, activo *bool, estadoAprobacion *models.EstadoAprobacion) ([]*models.User, error)
	GetVisitantes(ctx context.Context) ([]*models.User, error)
	GetByID(ctx context.Context, id uuid.UUID) (*models.User, error)
	Create(ctx context.Context, user *models.User) error
	Update(ctx context.Context, id uuid.UUID, updates map[string]interface{}) (*models.User, error)
	Delete(ctx context.Context, id uuid.UUID) error
	Approve(ctx context.Context, id uuid.UUID, rol *models.Rol) (*models.User, error)
	Reject(ctx context.Context, id uuid.UUID) (*models.User, error)
}

func NewUserHandler(userService userHandlerUserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

// callerRole returns the role stored in the request context by the auth middleware.
func callerRole(c *fiber.Ctx) string {
	rol, _ := c.Locals("user_rol").(string)
	return rol
}

// callerID returns the authenticated user ID stored in the request context.
func callerID(c *fiber.Ctx) string {
	id, _ := c.Locals("user_id").(string)
	return id
}

// List returns all users
// GET /api/users
func (h *UserHandler) List(c *fiber.Ctx) error {
	var estadoAprobacion *models.EstadoAprobacion
	if q := c.Query("estado_aprobacion"); q != "" {
		estado := models.EstadoAprobacion(q)
		if !estado.IsValid() {
			return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
				Error:   "validation_error",
				Message: "estado_aprobacion inválido. Valores: PENDIENTE, APROBADO, RECHAZADO",
			})
		}
		estadoAprobacion = &estado
	}

	users, err := h.userService.List(c.Context(), nil, nil, estadoAprobacion)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{
			Error:   "internal_error",
			Message: "Error al obtener usuarios",
		})
	}

	// Convert to response DTOs
	data := make([]dto.UserResponse, 0, len(users))
	for _, u := range users {
		data = append(data, dto.ToUserResponse(u))
	}

	return c.JSON(fiber.Map{
		"data": data,
	})
}

// GetVisitantes returns only visitors (for visita assignment)
// GET /api/users/visitantes
func (h *UserHandler) GetVisitantes(c *fiber.Ctx) error {
	users, err := h.userService.GetVisitantes(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{
			Error:   "internal_error",
			Message: "Error al obtener visitantes",
		})
	}

	// Convert to response DTOs
	data := make([]dto.UserResponse, 0, len(users))
	for _, u := range users {
		data = append(data, dto.ToUserResponse(u))
	}

	return c.JSON(fiber.Map{
		"data": data,
	})
}

// GetByID returns a single user
// GET /api/users/:id
func (h *UserHandler) GetByID(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "invalid_id",
			Message: "ID de usuario inválido",
		})
	}

	user, err := h.userService.GetByID(c.Context(), id)
	if err != nil {
		if err == repositories.ErrUserNotFound {
			return c.Status(fiber.StatusNotFound).JSON(dto.ErrorResponse{
				Error:   "not_found",
				Message: "Usuario no encontrado",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{
			Error:   "internal_error",
			Message: "Error al obtener usuario",
		})
	}

	return c.JSON(dto.ToUserResponse(user))
}

// Create registers a new user
// POST /api/users
func (h *UserHandler) Create(c *fiber.Ctx) error {
	var req dto.CreateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "bad_request",
			Message: "Datos inválidos",
		})
	}

	// Validation
	if req.Nombre == "" || req.Email == "" || req.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "validation_error",
			Message: "Campos requeridos: nombre, email, password",
		})
	}
	if len(req.Password) < MinPasswordLength {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "weak_password",
			Message: "La contraseña debe tener al menos 8 caracteres",
		})
	}

	rol := models.RolVisitante
	if req.Rol != "" {
		rol = models.Rol(req.Rol)
		if !rol.IsValid() {
			return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
				Error:   "validation_error",
				Message: "Rol inválido. Valores: SUPER_ADMIN, SUPERINTENDENTE, ANCIANO, VISITANTE",
			})
		}
	}

	user := &models.User{
		Nombre:   req.Nombre,
		Telefono: req.Telefono,
		Email:    req.Email,
		Password: req.Password,
		Rol:      rol,
		Activo:   true,
	}

	if rol == models.RolSuperAdmin && callerRole(c) != string(models.RolSuperAdmin) {
		return c.Status(fiber.StatusForbidden).JSON(dto.ErrorResponse{
			Error:   "forbidden",
			Message: "Solo un SUPER_ADMIN puede crear usuarios SUPER_ADMIN",
		})
	}

	if err := h.userService.Create(c.Context(), user); err != nil {
		if err == repositories.ErrUserEmailExists {
			return c.Status(fiber.StatusConflict).JSON(dto.ErrorResponse{
				Error:   "duplicate_email",
				Message: "El email ya está registrado",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{
			Error:   "internal_error",
			Message: "Error al crear usuario",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(dto.ToUserResponse(user))
}

// Update modifies an existing user
// PUT /api/users/:id
func (h *UserHandler) Update(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "invalid_id",
			Message: "ID de usuario inválido",
		})
	}

	var req dto.UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "bad_request",
			Message: "Datos inválidos",
		})
	}

	caller := callerRole(c)
	if id.String() == callerID(c) && req.Activo != nil && !*req.Activo {
		return c.Status(fiber.StatusForbidden).JSON(dto.ErrorResponse{
			Error:   "forbidden",
			Message: "No puedes desactivar tu propia cuenta",
		})
	}
	if req.Rol != nil && caller != string(models.RolSuperAdmin) {
		return c.Status(fiber.StatusForbidden).JSON(dto.ErrorResponse{
			Error:   "forbidden",
			Message: "Solo un SUPER_ADMIN puede cambiar roles",
		})
	}
	target, targetErr := h.userService.GetByID(c.Context(), id)
	if targetErr != nil {
		if targetErr == repositories.ErrUserNotFound {
			return c.Status(fiber.StatusNotFound).JSON(dto.ErrorResponse{
				Error:   "not_found",
				Message: "Usuario no encontrado",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{
			Error:   "internal_error",
			Message: "Error al obtener usuario",
		})
	}

	if caller != string(models.RolSuperAdmin) {
		if target.Rol == models.RolSuperAdmin {
			return c.Status(fiber.StatusForbidden).JSON(dto.ErrorResponse{
				Error:   "forbidden",
				Message: "No tienes permiso para modificar a un SUPER_ADMIN",
			})
		}
		if target.EstadoAprobacion != models.EstadoAprobacionAprobado {
			return c.Status(fiber.StatusForbidden).JSON(dto.ErrorResponse{
				Error:   "forbidden",
				Message: "Solo un SUPER_ADMIN puede modificar usuarios pendientes o rechazados",
			})
		}
	}

	updates := make(map[string]interface{})
	if req.Nombre != nil {
		updates["nombre"] = *req.Nombre
	}
	if req.Telefono != nil {
		updates["telefono"] = *req.Telefono
	}
	if req.TelefonoValidado != nil {
		updates["telefono_validado"] = *req.TelefonoValidado
	}
	if req.Email != nil {
		updates["email"] = *req.Email
	}
	if req.NotificacionesEmail != nil {
		updates["notificaciones_email"] = *req.NotificacionesEmail
	}
	if req.NotificacionesWhatsapp != nil {
		updates["notificaciones_whatsapp"] = *req.NotificacionesWhatsapp
	}
	if req.Activo != nil {
		updates["activo"] = *req.Activo
	}
	if req.Rol != nil {
		rol := models.Rol(*req.Rol)
		if !rol.IsValid() {
			return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
				Error:   "validation_error",
				Message: "Rol inválido. Valores: SUPER_ADMIN, SUPERINTENDENTE, ANCIANO, VISITANTE",
			})
		}
		updates["rol"] = rol
	}

	user, err := h.userService.Update(c.Context(), id, updates)
	if err != nil {
		if err == repositories.ErrUserNotFound {
			return c.Status(fiber.StatusNotFound).JSON(dto.ErrorResponse{
				Error:   "not_found",
				Message: "Usuario no encontrado",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{
			Error:   "internal_error",
			Message: "Error al actualizar usuario",
		})
	}

	return c.JSON(dto.ToUserResponse(user))
}

// Delete removes a user
// DELETE /api/users/:id
func (h *UserHandler) Delete(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "invalid_id",
			Message: "ID de usuario inválido",
		})
	}

	if id.String() == callerID(c) {
		return c.Status(fiber.StatusForbidden).JSON(dto.ErrorResponse{
			Error:   "forbidden",
			Message: "No puedes eliminar tu propia cuenta",
		})
	}
	if callerRole(c) != string(models.RolSuperAdmin) {
		target, err := h.userService.GetByID(c.Context(), id)
		if err != nil {
			if err == repositories.ErrUserNotFound {
				return c.Status(fiber.StatusNotFound).JSON(dto.ErrorResponse{
					Error:   "not_found",
					Message: "Usuario no encontrado",
				})
			}
			return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{
				Error:   "internal_error",
				Message: "Error al obtener usuario",
			})
		}
		if target.Rol == models.RolSuperAdmin {
			return c.Status(fiber.StatusForbidden).JSON(dto.ErrorResponse{
				Error:   "forbidden",
				Message: "No tienes permiso para eliminar a un SUPER_ADMIN",
			})
		}
	}

	if err := h.userService.Delete(c.Context(), id); err != nil {
		if err == repositories.ErrUserNotFound {
			return c.Status(fiber.StatusNotFound).JSON(dto.ErrorResponse{
				Error:   "not_found",
				Message: "Usuario no encontrado",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{
			Error:   "internal_error",
			Message: "Error al eliminar usuario",
		})
	}

	return c.SendStatus(fiber.StatusNoContent)
}

// Approve activates a pending self-registered user.
// POST /api/users/:id/approve
func (h *UserHandler) Approve(c *fiber.Ctx) error {
	if callerRole(c) != string(models.RolSuperAdmin) {
		return c.Status(fiber.StatusForbidden).JSON(dto.ErrorResponse{
			Error:   "forbidden",
			Message: "Solo un SUPER_ADMIN puede aprobar registros",
		})
	}

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "invalid_id",
			Message: "ID de usuario inválido",
		})
	}

	var req dto.ApproveUserRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "bad_request",
			Message: "Datos inválidos",
		})
	}

	var rol *models.Rol
	if req.Rol != nil && *req.Rol != "" {
		r := models.Rol(*req.Rol)
		if !r.IsValid() {
			return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
				Error:   "validation_error",
				Message: "Rol inválido",
			})
		}
		rol = &r
	}

	user, err := h.userService.Approve(c.Context(), id, rol)
	if err != nil {
		if err == repositories.ErrUserNotFound {
			return c.Status(fiber.StatusNotFound).JSON(dto.ErrorResponse{
				Error:   "not_found",
				Message: "Usuario no encontrado",
			})
		}
		if errors.Is(err, services.ErrUserNotPending) {
			return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
				Error:   "not_pending",
				Message: "El usuario no está pendiente de aprobación",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{
			Error:   "internal_error",
			Message: "Error al aprobar usuario",
		})
	}

	return c.JSON(dto.ToUserResponse(user))
}

// Reject declines a pending self-registered user.
// POST /api/users/:id/reject
func (h *UserHandler) Reject(c *fiber.Ctx) error {
	if callerRole(c) != string(models.RolSuperAdmin) {
		return c.Status(fiber.StatusForbidden).JSON(dto.ErrorResponse{
			Error:   "forbidden",
			Message: "Solo un SUPER_ADMIN puede rechazar registros",
		})
	}

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "invalid_id",
			Message: "ID de usuario inválido",
		})
	}

	user, err := h.userService.Reject(c.Context(), id)
	if err != nil {
		if err == repositories.ErrUserNotFound {
			return c.Status(fiber.StatusNotFound).JSON(dto.ErrorResponse{
				Error:   "not_found",
				Message: "Usuario no encontrado",
			})
		}
		if errors.Is(err, services.ErrUserNotPending) {
			return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
				Error:   "not_pending",
				Message: "El usuario no está pendiente de aprobación",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{
			Error:   "internal_error",
			Message: "Error al rechazar usuario",
		})
	}

	return c.JSON(dto.ToUserResponse(user))
}
