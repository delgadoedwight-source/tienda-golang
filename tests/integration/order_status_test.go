package integration

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"github.com/cleanarch/ecommerce-api/entity"
	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestUI_OrderStatusModalAndUpdate verifica que el modal muestra los productos
// de la orden y que el handler web permite cambiar el estado.
func TestUI_OrderStatusModalAndUpdate(t *testing.T) {
	a := setupUITestApp(t)
	a.createUser(t, "admin-status@ui.test", entity.RoleAdmin)
	a.createUser(t, "buyer-status@ui.test", entity.RoleCustomer)

	product := entity.Product{
		Name:     "Teclado Modal",
		Price:    12.5,
		Stock:    10,
		Category: "perifericos",
	}
	require.NoError(t, a.db.Create(&product).Error)

	order := entity.Order{
		UserID: 1,
		Items: []entity.OrderItem{{
			ProductID: product.ID,
			Quantity:  2,
			UnitPrice: product.Price,
		}},
		Total:  25,
		Status: entity.OrderStatusPending,
	}
	require.NoError(t, a.db.Create(&order).Error)

	cookie := a.loginWeb(t, "admin-status@ui.test")

	// El panel renderiza el botón y el modal con el detalle de la orden.
	resp := a.doUIRequest(t, http.MethodGet, "/ui", nil, cookie)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)

	panel := readBody(t, resp)
	assert.Contains(t, panel, fmt.Sprintf(`id="order-modal-%d"`, order.ID))
	assert.Contains(t, panel, fmt.Sprintf(`data-order-modal-open="%d"`, order.ID))
	assert.Contains(t, panel, "Teclado Modal")
	assert.Contains(t, panel, ">2</td>")
	assert.Contains(t, panel, "$12.50")

	// Cambio de estado desde el modal.
	form := url.Values{}
	form.Set("orderId", fmt.Sprint(order.ID))
	form.Set("status", "paid")

	resp = doUIFormRequest(t, a, "/ui/orders/status", form, cookie)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Header.Get("Content-Type"), "application/json")

	var data struct {
		ID     uint   `json:"id"`
		Status string `json:"status"`
		Badge  string `json:"badge"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&data))
	assert.Equal(t, order.ID, data.ID)
	assert.Equal(t, "paid", data.Status)
	assert.Contains(t, data.Badge, fmt.Sprintf(`id="order-status-%d"`, order.ID))
	assert.Contains(t, data.Badge, "paid")

	// El cambio se persistió.
	require.NoError(t, a.db.First(&order, order.ID).Error)
	assert.Equal(t, entity.OrderStatusPaid, order.Status)
}

// TestUI_OrderStatusValidation comprueba roles y estados permitidos.
func TestUI_OrderStatusValidation(t *testing.T) {
	a := setupUITestApp(t)
	a.createUser(t, "admin-validate@ui.test", entity.RoleAdmin)
	a.createUser(t, "customer-validate@ui.test", entity.RoleCustomer)

	order := entity.Order{UserID: 1, Total: 10, Status: entity.OrderStatusPending}
	require.NoError(t, a.db.Create(&order).Error)

	adminCookie := a.loginWeb(t, "admin-validate@ui.test")
	customerCookie := a.loginWeb(t, "customer-validate@ui.test")

	// Un cliente no puede cambiar estados.
	form := url.Values{}
	form.Set("orderId", fmt.Sprint(order.ID))
	form.Set("status", "paid")
	resp := doUIFormRequest(t, a, "/ui/orders/status", form, customerCookie)
	require.Equal(t, fiber.StatusForbidden, resp.StatusCode)

	// Un administrador no puede usar un estado arbitrario.
	form.Set("status", "unknown")
	resp = doUIFormRequest(t, a, "/ui/orders/status", form, adminCookie)
	require.Equal(t, fiber.StatusBadRequest, resp.StatusCode)

	// Tampoco puede actualizar una orden inexistente.
	form.Set("orderId", "99999")
	form.Set("status", "paid")
	resp = doUIFormRequest(t, a, "/ui/orders/status", form, adminCookie)
	require.Equal(t, fiber.StatusNotFound, resp.StatusCode)
}
