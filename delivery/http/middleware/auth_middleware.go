package middleware

import (
	"strings"

	"github.com/cleanarch/ecommerce-api/delivery/http/dto"
	"github.com/cleanarch/ecommerce-api/pkg/jwt"
	"github.com/gofiber/fiber/v3"
)

// AuthMiddleware valida el token JWT y expone los claims en el contexto.
func AuthMiddleware(jwtManager *jwt.Manager) fiber.Handler {
	return func(c fiber.Ctx) error {
		// Extraer el token del header "Authorization: Bearer <token>"
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(dto.ErrorResponse{Error: "missing authorization header"})
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			return c.Status(fiber.StatusUnauthorized).JSON(dto.ErrorResponse{Error: "invalid authorization header format"})
		}

		// Validar el token y obtener los claims
		claims, err := jwtManager.Validate(parts[1])
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(dto.ErrorResponse{Error: "invalid or expired token"})
		}

		// Inyectar los datos del usuario en el contexto para los handlers
		c.Locals("user_id", claims.UserID)
		c.Locals("email", claims.Email)
		c.Locals("role", claims.Role)

		return c.Next()
	}
}

// AdminOnly restringe el acceso a usuarios con rol administrador.
func AdminOnly() fiber.Handler {
	return func(c fiber.Ctx) error {
		role, _ := c.Locals("role").(string)
		if role != "admin" {
			return c.Status(fiber.StatusForbidden).JSON(dto.ErrorResponse{Error: "admin access required"})
		}
		return c.Next()
	}
}
