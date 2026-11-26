package middleware

import (
	"strings"

	webdatastar "github.com/cleanarch/ecommerce-api/pkg/datastar"
	"github.com/cleanarch/ecommerce-api/pkg/jwt"
	"github.com/gofiber/fiber/v3"
	ds "github.com/starfederation/datastar-go/datastar"
)

// AccessTokenCookie es el nombre de la cookie HttpOnly usada por la interfaz web.
const AccessTokenCookie = "access_token"

// WebAuthMiddleware protege la interfaz gráfica. Acepta el JWT desde la cookie
// HttpOnly o desde el header Authorization: Bearer.
func WebAuthMiddleware(jwtManager *jwt.Manager) fiber.Handler {
	return func(c fiber.Ctx) error {
		token := c.Cookies(AccessTokenCookie)
		if token == "" {
			token = c.Bearer()
		}

		if token != "" {
			if claims, err := jwtManager.Validate(token); err == nil {
				c.Locals("user_id", claims.UserID)
				c.Locals("email", claims.Email)
				c.Locals("role", claims.Role)
				return c.Next()
			}
		}

		// Las peticiones de Datastar deben recibir un redirect por SSE para
		// que el navegador navegue sin romper el stream.
		if isDatastarRequest(c) {
			return webdatastar.Stream(c, func(sse *ds.ServerSentEventGenerator) error {
				return sse.Redirect("/ui/login")
			})
		}

		return c.Redirect().To("/ui/login")
	}
}

// isDatastarRequest indica si la petición fue iniciada por Datastar.
func isDatastarRequest(c fiber.Ctx) bool {
	if c.Get("Datastar-Request") != "" {
		return true
	}
	return strings.Contains(c.Get(fiber.HeaderAccept), "text/event-stream")
}
