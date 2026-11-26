package integration

import (
	"io"
	"net/http"
	"strings"
	"testing"

	httpdelivery "github.com/cleanarch/ecommerce-api/delivery/http"
	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestSwaggerDocsServed verifica que el spec OpenAPI generado por go-swagger se
// sirva en /swagger.json y que la Swagger UI esté disponible en /docs,
// montados sobre Fiber v3 a través del adaptor net/http.
func TestSwaggerDocsServed(t *testing.T) {
	app := fiber.New()
	httpdelivery.RegisterDocs(app)

	// El documento OpenAPI debe servirse como JSON válido y no vacío.
	req, err := http.NewRequest("GET", "http://localhost/swagger.json", nil)
	require.NoError(t, err)
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	assert.Contains(t, string(body), `"swagger"`)

	// La UI de Swagger debe servirse como HTML.
	req, err = http.NewRequest("GET", "http://localhost/docs", nil)
	require.NoError(t, err)
	resp, err = app.Test(req, fiber.TestConfig{Timeout: 0})
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
	assert.True(t, strings.HasPrefix(resp.Header.Get("Content-Type"), "text/html"))
}
