package middleware

import (
	"context"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"cong-alameda-backend/internal/models"
	"cong-alameda-backend/pkg/jwt"
)

// UserLookup is the subset of the user service used to validate the current
// user state on every authenticated request.
type UserLookup interface {
	GetByID(ctx context.Context, id uuid.UUID) (*models.User, error)
}

type AuthMiddleware struct {
	jwtManager *jwt.JWTManager
	users      UserLookup
}

func NewAuthMiddleware(jwtManager *jwt.JWTManager, users UserLookup) *AuthMiddleware {
	return &AuthMiddleware{jwtManager: jwtManager, users: users}
}

func (m *AuthMiddleware) Authenticate() fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Token requerido",
			})
		}

		// Extract token from "Bearer <token>"
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Formato de token inválido",
			})
		}

		tokenString := parts[1]
		claims, err := m.jwtManager.ValidateToken(tokenString)
		if err != nil {
			if err == jwt.ErrExpiredToken {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
					"error": "Token expirado",
				})
			}
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Token inválido",
			})
		}

		// Re-validate the user against the database so deactivated accounts and
		// role changes take effect immediately instead of waiting for expiry.
		if m.users == nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "No autorizado",
			})
		}
		user, err := m.users.GetByID(c.Context(), claims.UserID)
		if err != nil || user == nil || !user.Activo {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Usuario no válido o inactivo",
			})
		}

		// Store verified user data in context (convert UUID to string).
		c.Locals("user_id", user.ID.String())
		c.Locals("user_email", user.Email)
		c.Locals("user_rol", string(user.Rol))

		return c.Next()
	}
}

// RequireRole checks if user has the required role
func (m *AuthMiddleware) RequireRole(roles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userRol, ok := c.Locals("user_rol").(string)
		if ok {
			for _, role := range roles {
				if userRol == role {
					return c.Next()
				}
			}
		}

		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "No tienes permiso para acceder a este recurso",
		})
	}
}

// CORSMiddleware handles CORS
func CORSMiddleware(allowedOrigins string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		origin := strings.TrimSpace(allowedOrigins)
		if origin != "" {
			c.Set("Access-Control-Allow-Origin", origin)
			if origin != "*" {
				c.Set("Access-Control-Allow-Credentials", "true")
			}
		}
		c.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Method() == "OPTIONS" {
			return c.SendStatus(fiber.StatusNoContent)
		}

		return c.Next()
	}
}

// RequestLogger logs request information
func RequestLogger() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()

		// Process request
		err := c.Next()

		// Log after request
		duration := time.Since(start)
		c.Locals("latency", duration)

		// In production, use proper logging
		if c.Response().StatusCode() >= 400 {
			// Log error requests
		}

		return err
	}
}
