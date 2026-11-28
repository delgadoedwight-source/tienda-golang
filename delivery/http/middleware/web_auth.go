package middleware

import (
	"net/url"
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

// OptionalStoreAuth hidrata la sesión de la tienda cuando existe, pero permite
// navegar de forma anónima. Así la barra puede mostrar el email del usuario sin
// exigir login para ver el catálogo.
func OptionalStoreAuth(jwtManager *jwt.Manager) fiber.Handler {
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
			}
		}

		return c.Next()
	}
}

// StoreAuthMiddleware protege las acciones de la tienda pública. Las peticiones
// JSON (checkout) reciben 401 para que el carrito pueda redirigir al login; el
// resto redirige al formulario conservando la URL de retorno.
func StoreAuthMiddleware(jwtManager *jwt.Manager) fiber.Handler {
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

		// El checkout se consume con fetch, por lo que debe responder JSON.
		if strings.Contains(string(c.Request().URI().Path()), "/checkout") ||
			strings.Contains(c.Get(fiber.HeaderAccept), "application/json") {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   "unauthorized",
				"message": "inicia sesión para continuar",
			})
		}

		next := url.QueryEscape(c.OriginalURL())
		return c.Redirect().To("/shop/login?next=" + next)
	}
}

// isDatastarRequest indica si la petición fue iniciada por Datastar.
func isDatastarRequest(c fiber.Ctx) bool {
	if c.Get("Datastar-Request") != "" {
		return true
	}
	return strings.Contains(c.Get(fiber.HeaderAccept), "text/event-stream")
}
