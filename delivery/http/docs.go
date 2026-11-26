package http

import (
	"net/http"

	"github.com/cleanarch/ecommerce-api/docs"
	"github.com/go-openapi/runtime/server-middleware/docui"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/adaptor"
)

// RegisterDocs monta la UI de Swagger (runtime de go-swagger) y el spec OpenAPI
// generado por la CLI de go-swagger.
//
// El spec (docs/swagger.json) se genera con:
//
//	swagger generate spec -o docs/swagger.json -m ./cmd/api
//
// Se sirve en /swagger.json y la UI queda disponible en /docs.
func RegisterDocs(app *fiber.App) {
	// next terminal: cualquier ruta que docui no maneje responde 404.
	notFound := http.NotFoundHandler()

	// Spec OpenAPI 2.0 en /swagger.json
	specHandler := docui.ServeSpec(docs.SwaggerJSON, notFound, docui.WithSpecPath("/swagger.json"))

	// Swagger UI en /docs, apuntando al spec en /swagger.json
	uiHandler := docui.SwaggerUI(
		specHandler,
		docui.WithUIPath("docs"),
		docui.WithSpecURL("/swagger.json"),
		docui.WithUITitle("E-Commerce API"),
	)

	ui := adaptor.HTTPHandler(uiHandler)
	app.Get("/docs", ui)
	app.Get("/docs/", ui)
	app.Get("/swagger.json", ui)

	// Compatibilidad con la ruta de documentación anterior
	app.Get("/swagger", func(c fiber.Ctx) error {
		return c.Redirect().To("/docs")
	})
}
