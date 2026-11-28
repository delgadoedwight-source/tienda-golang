package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/cleanarch/ecommerce-api/delivery/http/middleware"
	"github.com/cleanarch/ecommerce-api/entity"
	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// doShopForm envía un formulario de la tienda con el header de Datastar.
func doShopForm(t *testing.T, a *uiTestApp, path string, form url.Values, cookie *http.Cookie) *http.Response {
	t.Helper()

	req, err := http.NewRequest(http.MethodPost, "http://localhost"+path, strings.NewReader(form.Encode()))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Datastar-Request", "true")
	if cookie != nil {
		req.AddCookie(cookie)
	}

	resp, err := a.app.Test(req, fiber.TestConfig{Timeout: 0})
	require.NoError(t, err)
	return resp
}

// doShopJSON ejecuta peticiones JSON (checkout) contra la tienda.
func doShopJSON(t *testing.T, a *uiTestApp, path string, body []byte, cookie *http.Cookie) *http.Response {
	t.Helper()

	req, err := http.NewRequest(http.MethodPost, "http://localhost"+path, bytes.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if cookie != nil {
		req.AddCookie(cookie)
	}

	resp, err := a.app.Test(req, fiber.TestConfig{Timeout: 0})
	require.NoError(t, err)
	return resp
}

// shopCookie extrae la cookie de sesión de una respuesta SSE.
func shopCookie(t *testing.T, resp *http.Response) *http.Cookie {
	t.Helper()
	for _, cookie := range resp.Cookies() {
		if cookie.Name == middleware.AccessTokenCookie {
			return cookie
		}
	}
	t.Fatal("no se encontró la cookie de sesión de la tienda")
	return nil
}

// TestStore_HomeFiltersAndLoadMore verifica el catálogo público, el filtro
// combinado y la carga incremental de productos.
func TestStore_HomeFiltersAndLoadMore(t *testing.T) {
	a := setupUITestApp(t)

	for i := 1; i <= 10; i++ {
		category := "perifericos"
		name := fmt.Sprintf("Producto %d", i)
		if i > 8 {
			name = fmt.Sprintf("Monitor %d", i)
			category = "pantallas"
		}
		require.NoError(t, a.db.Create(&entity.Product{
			Name:        name,
			Description: "Producto de prueba",
			Price:       float64(i) * 10,
			Stock:       5,
			Category:    category,
		}).Error)
	}

	resp := a.doUIRequest(t, http.MethodGet, "/shop", nil, nil)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)

	home := readBody(t, resp)
	assert.Contains(t, home, "FreshCart")
	assert.Contains(t, home, "Monitor 10")
	assert.NotContains(t, home, "Producto 1<")
	assert.Contains(t, home, "Cargar más productos")
	assert.Contains(t, home, "Mostrando 8 de 10")
	assert.Contains(t, home, "perifericos")
	assert.Contains(t, home, "data-add-to-cart")

	// Filtro combinado por nombre y categoría.
	resp = a.doUIRequest(t, http.MethodGet, `/shop/products?datastar={"searchName":"producto","category":"perifericos"}`, nil, nil)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)

	filtered := readBody(t, resp)
	assert.Contains(t, filtered, "Producto 7")
	assert.NotContains(t, filtered, "Monitor 9")

	// La segunda página se agrega al grid existente.
	resp = a.doUIRequest(t, http.MethodGet, `/shop/products/more?datastar={"searchName":"","category":"","page":1}`, nil, nil)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)

	more := readBody(t, resp)
	assert.Contains(t, more, "Producto 2")
	assert.Contains(t, more, "Mostrando los 10 productos")
	assert.NotContains(t, more, "Cargar más productos")
}

// TestStore_RegisterCheckoutAndOrders cubre el flujo completo de compra:
// registro con cookie, checkout JSON y visualización del pedido.
func TestStore_RegisterCheckoutAndOrders(t *testing.T) {
	a := setupUITestApp(t)

	require.NoError(t, a.db.Create(&entity.Product{
		Name:     "Teclado FreshCart",
		Price:    25.5,
		Stock:    4,
		Category: "perifericos",
	}).Error)

	var product entity.Product
	require.NoError(t, a.db.Where("name = ?", "Teclado FreshCart").First(&product).Error)

	// Registro desde el carrito: la respuesta debe conservar el retorno.
	form := url.Values{}
	form.Set("name", "Cliente Tienda")
	form.Set("email", "buyer@shop.test")
	form.Set("password", "password123")
	form.Set("next", "/shop/cart")

	resp := doShopForm(t, a, "/shop/register", form, nil)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)
	assert.Contains(t, readBody(t, resp), "/shop/cart")
	cookie := shopCookie(t, resp)

	// Checkout protegido con la cookie de la tienda.
	payload, err := json.Marshal(map[string]any{
		"items": []map[string]any{{"product_id": product.ID, "quantity": 2}},
	})
	require.NoError(t, err)

	resp = doShopJSON(t, a, "/shop/checkout", payload, cookie)
	require.Equal(t, fiber.StatusCreated, resp.StatusCode)

	var checkout struct {
		OrderID uint    `json:"order_id"`
		Total   float64 `json:"total"`
		Status  string  `json:"status"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&checkout))
	assert.NotZero(t, checkout.OrderID)
	assert.InDelta(t, 51.0, checkout.Total, 0.001)
	assert.Equal(t, string(entity.OrderStatusPending), checkout.Status)

	// El caso de uso de órdenes descontó el stock de forma transaccional.
	require.NoError(t, a.db.First(&product, product.ID).Error)
	assert.Equal(t, 2, product.Stock)

	// Historial visible para el cliente autenticado.
	resp = a.doUIRequest(t, http.MethodGet, "/shop/orders", nil, cookie)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)

	ordersPage := readBody(t, resp)
	assert.Contains(t, ordersPage, fmt.Sprintf("Orden #%d", checkout.OrderID))
	assert.Contains(t, ordersPage, "Teclado FreshCart")
}

// TestStore_CheckoutRequiresSession comprueba que sin sesión no se puede
// finalizar la compra y que la respuesta es JSON para el fetch del carrito.
func TestStore_CheckoutRequiresSession(t *testing.T) {
	a := setupUITestApp(t)

	payload, err := json.Marshal(map[string]any{
		"items": []map[string]any{{"product_id": 1, "quantity": 1}},
	})
	require.NoError(t, err)

	resp := doShopJSON(t, a, "/shop/checkout", payload, nil)
	require.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)
	assert.Contains(t, resp.Header.Get("Content-Type"), "application/json")
	assert.Contains(t, readBody(t, resp), "unauthorized")
}

// TestStore_LoginWithNext verifica el redirect posterior al ingreso.
func TestStore_LoginWithNext(t *testing.T) {
	a := setupUITestApp(t)
	a.createUser(t, "login@shop.test", entity.RoleCustomer)

	resp := a.doUIRequest(t, http.MethodGet, "/shop/login?next=%2Fshop%2Fcart", nil, nil)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)
	assert.Contains(t, readBody(t, resp), `name="next" value="/shop/cart"`)

	form := url.Values{}
	form.Set("email", "login@shop.test")
	form.Set("password", "password123")
	form.Set("next", "/shop/cart")

	resp = doShopForm(t, a, "/shop/login", form, nil)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)
	assert.Contains(t, readBody(t, resp), "/shop/cart")
	require.NotNil(t, shopCookie(t, resp))
}
