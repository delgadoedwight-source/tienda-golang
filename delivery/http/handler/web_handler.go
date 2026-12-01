package handler

import (
	"bytes"
	"fmt"
	"html"
	"strconv"

	"github.com/cleanarch/ecommerce-api/delivery/http/dto"
	webdatastar "github.com/cleanarch/ecommerce-api/pkg/datastar"
	"github.com/cleanarch/ecommerce-api/pkg/upload"
	"github.com/cleanarch/ecommerce-api/usecase"
	"github.com/gofiber/fiber/v3"
	ds "github.com/starfederation/datastar-go/datastar"
)

// Tamaños de página del panel para productos, usuarios y órdenes.
const (
	webPageSize      = 6
	webUserPageSize  = 5
	webOrderPageSize = 5
)

// WebHandler sirve la interfaz gráfica del catálogo (Datastar + Tailwind).
type WebHandler struct {
	productUseCase  *usecase.ProductUseCase
	categoryUseCase *usecase.CategoryUseCase
	authUseCase     *usecase.AuthUseCase
	orderUseCase    *usecase.OrderUseCase
	uploadConfig    upload.Config
	views           fiber.Views
}

// NewWebHandler crea una nueva instancia de WebHandler.
func NewWebHandler(
	productUseCase *usecase.ProductUseCase,
	categoryUseCase *usecase.CategoryUseCase,
	authUseCase *usecase.AuthUseCase,
	orderUseCase *usecase.OrderUseCase,
	uploadConfig upload.Config,
	views fiber.Views,
) *WebHandler {
	return &WebHandler{
		productUseCase:  productUseCase,
		categoryUseCase: categoryUseCase,
		authUseCase:     authUseCase,
		orderUseCase:    orderUseCase,
		uploadConfig:    uploadConfig,
		views:           views,
	}
}

// webSignals representa las señales de Datastar usadas por el panel.
// Cada sección usa su propio prefijo para no mezclar filtros ni paginación:
// productos (searchName/searchCategory/page), usuarios (userSearchName/userPage)
// y órdenes (orderStatus/orderPage).
type webSignals struct {
	SearchName     string  `json:"searchName"`
	SearchCategory string  `json:"searchCategory"`
	Page           int     `json:"page"`
	UserSearchName string  `json:"userSearchName"`
	UserPage       int     `json:"userPage"`
	OrderStatus    string  `json:"orderStatus"`
	OrderPage      int     `json:"orderPage"`
	Name           string  `json:"name"`
	Description    string  `json:"description"`
	Price          float64 `json:"price"`
	Stock          int     `json:"stock"`
	Category       string  `json:"category"`
	CategoryID     string  `json:"categoryId"`
	NewCategory    string  `json:"newCategory"`
	ImageURL       string  `json:"imageUrl"`
}

// Index renderiza la página principal del panel.
func (h *WebHandler) Index(c fiber.Ctx) error {
	resp, err := h.productUseCase.GetByName("", 0, 1, webPageSize)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}

	categories, err := h.categoryUseCase.List()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}

	data := fiber.Map{
		"Title":      "Productos",
		"Email":      c.Locals("email"),
		"Products":   resp.Data,
		"Categories": categories,
		"Total":      resp.Total,
		"IsAdmin":    isAdmin(c),
		"HasMore":    hasMore(1, webPageSize, resp.Total),
		"Shown":      shownCount(1, webPageSize, resp.Total),
	}

	// Las secciones de usuarios y órdenes solo están disponibles para admin.
	if isAdmin(c) {
		usersResp, err := h.authUseCase.ListUsers("", 1, webUserPageSize)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
		}
		data["Users"] = usersResp.Data
		data["UsersTotal"] = usersResp.Total
		data["UsersHasMore"] = hasMore(1, webUserPageSize, usersResp.Total)
		data["UsersShown"] = shownCount(1, webUserPageSize, usersResp.Total)

		ordersResp, err := h.orderUseCase.ListAll("", 1, webOrderPageSize)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
		}
		data["Orders"] = ordersResp.Data
		data["OrdersTotal"] = ordersResp.Total
		data["OrdersHasMore"] = hasMore(1, webOrderPageSize, ordersResp.Total)
		data["OrdersShown"] = shownCount(1, webOrderPageSize, ordersResp.Total)
	}

	return c.Render("index", data, "layouts/base")
}

// LoginPage renderiza el formulario de acceso.
func (h *WebHandler) LoginPage(c fiber.Ctx) error {
	return c.Render("login", fiber.Map{
		"Title": "Iniciar sesión",
	}, "layouts/auth")
}

// Login autentica al usuario y guarda el JWT en una cookie HttpOnly.
func (h *WebHandler) Login(c fiber.Ctx) error {
	resp, err := h.authUseCase.Login(&dto.LoginRequest{
		Email:    c.FormValue("email"),
		Password: c.FormValue("password"),
	})
	if err != nil {
		return webdatastar.Stream(c, func(sse *ds.ServerSentEventGenerator) error {
			return sse.PatchElements(alertHTML("login-error", "Credenciales inválidas", "error"))
		})
	}

	c.Cookie(&fiber.Cookie{
		Name:     "access_token",
		Value:    resp.Token,
		Path:     "/",
		HTTPOnly: true,
		SameSite: "Lax",
		MaxAge:   86400,
	})

	return webdatastar.Stream(c, func(sse *ds.ServerSentEventGenerator) error {
		return sse.Redirect("/ui")
	})
}

// Logout elimina la cookie de sesión.
func (h *WebHandler) Logout(c fiber.Ctx) error {
	c.ClearCookie("access_token")
	return c.Redirect().To("/ui/login")
}

// ProductGrid aplica los filtros de nombre/categoría y reinicia la paginación.
func (h *WebHandler) ProductGrid(c fiber.Ctx) error {
	var s webSignals
	if err := webdatastar.ReadSignals(c, &s); err != nil {
		return h.flash(c, "No se pudieron leer los filtros", "error")
	}

	resp, err := h.productUseCase.GetByName(s.SearchName, parseUintString(s.SearchCategory), 1, webPageSize)
	if err != nil {
		return h.flash(c, err.Error(), "error")
	}

	grid, err := h.gridHTML(resp.Data, isAdmin(c))
	if err != nil {
		return h.flash(c, err.Error(), "error")
	}
	more, err := h.loadMoreHTML(1, resp.Total)
	if err != nil {
		return h.flash(c, err.Error(), "error")
	}
	count, err := h.countHTML(resp.Total)
	if err != nil {
		return h.flash(c, err.Error(), "error")
	}

	return webdatastar.Stream(c, func(sse *ds.ServerSentEventGenerator) error {
		if err := sse.PatchElements(grid); err != nil {
			return err
		}
		if err := sse.PatchElements(more); err != nil {
			return err
		}
		if err := sse.PatchElements(count); err != nil {
			return err
		}
		return sse.MarshalAndPatchSignals(map[string]any{"page": 1})
	})
}

// LoadMore agrega la siguiente página de productos al grid existente.
func (h *WebHandler) LoadMore(c fiber.Ctx) error {
	var s webSignals
	if err := webdatastar.ReadSignals(c, &s); err != nil {
		return h.flash(c, "No se pudieron leer los filtros", "error")
	}

	page := s.Page + 1
	if page < 2 {
		page = 2
	}

	resp, err := h.productUseCase.GetByName(s.SearchName, parseUintString(s.SearchCategory), page, webPageSize)
	if err != nil {
		return h.flash(c, err.Error(), "error")
	}

	cards, err := h.cardsHTML(resp.Data, isAdmin(c))
	if err != nil {
		return h.flash(c, err.Error(), "error")
	}
	more, err := h.loadMoreHTML(page, resp.Total)
	if err != nil {
		return h.flash(c, err.Error(), "error")
	}
	count, err := h.countHTML(resp.Total)
	if err != nil {
		return h.flash(c, err.Error(), "error")
	}

	return webdatastar.Stream(c, func(sse *ds.ServerSentEventGenerator) error {
		if len(resp.Data) > 0 {
			if err := sse.PatchElements(
				cards,
				ds.WithSelector("#product-grid"),
				ds.WithMode(ds.ElementPatchModeAppend),
			); err != nil {
				return err
			}
		}
		if err := sse.PatchElements(more); err != nil {
			return err
		}
		if err := sse.PatchElements(count); err != nil {
			return err
		}
		return sse.MarshalAndPatchSignals(map[string]any{"page": page})
	})
}

// Users lista usuarios con su cantidad de órdenes y filtro por nombre.
func (h *WebHandler) Users(c fiber.Ctx) error {
	if !isAdmin(c) {
		return h.flash(c, "Se requiere rol de administrador", "error")
	}

	var s webSignals
	if err := webdatastar.ReadSignals(c, &s); err != nil {
		return h.flash(c, "No se pudieron leer los filtros", "error")
	}

	resp, err := h.authUseCase.ListUsers(s.UserSearchName, 1, webUserPageSize)
	if err != nil {
		return h.flash(c, err.Error(), "error")
	}

	list, err := h.userListHTML(resp.Data)
	if err != nil {
		return h.flash(c, err.Error(), "error")
	}
	more, err := h.userLoadMoreHTML(1, resp.Total)
	if err != nil {
		return h.flash(c, err.Error(), "error")
	}
	count, err := h.userCountHTML(resp.Total)
	if err != nil {
		return h.flash(c, err.Error(), "error")
	}

	return webdatastar.Stream(c, func(sse *ds.ServerSentEventGenerator) error {
		if err := sse.PatchElements(list); err != nil {
			return err
		}
		if err := sse.PatchElements(more); err != nil {
			return err
		}
		if err := sse.PatchElements(count); err != nil {
			return err
		}
		return sse.MarshalAndPatchSignals(map[string]any{"userPage": 1})
	})
}

// UsersMore agrega la siguiente página de usuarios al listado existente.
func (h *WebHandler) UsersMore(c fiber.Ctx) error {
	if !isAdmin(c) {
		return h.flash(c, "Se requiere rol de administrador", "error")
	}

	var s webSignals
	if err := webdatastar.ReadSignals(c, &s); err != nil {
		return h.flash(c, "No se pudieron leer los filtros", "error")
	}

	page := s.UserPage + 1
	if page < 2 {
		page = 2
	}

	resp, err := h.authUseCase.ListUsers(s.UserSearchName, page, webUserPageSize)
	if err != nil {
		return h.flash(c, err.Error(), "error")
	}

	rows, err := h.userRowsHTML(resp.Data)
	if err != nil {
		return h.flash(c, err.Error(), "error")
	}
	more, err := h.userLoadMoreHTML(page, resp.Total)
	if err != nil {
		return h.flash(c, err.Error(), "error")
	}
	count, err := h.userCountHTML(resp.Total)
	if err != nil {
		return h.flash(c, err.Error(), "error")
	}

	return webdatastar.Stream(c, func(sse *ds.ServerSentEventGenerator) error {
		if len(resp.Data) > 0 {
			if err := sse.PatchElements(
				rows,
				ds.WithSelector("#user-list"),
				ds.WithMode(ds.ElementPatchModeAppend),
			); err != nil {
				return err
			}
		}
		if err := sse.PatchElements(more); err != nil {
			return err
		}
		if err := sse.PatchElements(count); err != nil {
			return err
		}
		return sse.MarshalAndPatchSignals(map[string]any{"userPage": page})
	})
}

// Orders lista órdenes con filtro por estado.
func (h *WebHandler) Orders(c fiber.Ctx) error {
	if !isAdmin(c) {
		return h.flash(c, "Se requiere rol de administrador", "error")
	}

	var s webSignals
	if err := webdatastar.ReadSignals(c, &s); err != nil {
		return h.flash(c, "No se pudieron leer los filtros", "error")
	}

	resp, err := h.orderUseCase.ListAll(s.OrderStatus, 1, webOrderPageSize)
	if err != nil {
		return h.flash(c, err.Error(), "error")
	}

	list, err := h.orderListHTML(resp.Data)
	if err != nil {
		return h.flash(c, err.Error(), "error")
	}
	more, err := h.orderLoadMoreHTML(1, resp.Total)
	if err != nil {
		return h.flash(c, err.Error(), "error")
	}
	count, err := h.orderCountHTML(resp.Total)
	if err != nil {
		return h.flash(c, err.Error(), "error")
	}

	return webdatastar.Stream(c, func(sse *ds.ServerSentEventGenerator) error {
		if err := sse.PatchElements(list); err != nil {
			return err
		}
		if err := sse.PatchElements(more); err != nil {
			return err
		}
		if err := sse.PatchElements(count); err != nil {
			return err
		}
		return sse.MarshalAndPatchSignals(map[string]any{"orderPage": 1})
	})
}

// OrdersMore agrega la siguiente página de órdenes al listado existente.
func (h *WebHandler) OrdersMore(c fiber.Ctx) error {
	if !isAdmin(c) {
		return h.flash(c, "Se requiere rol de administrador", "error")
	}

	var s webSignals
	if err := webdatastar.ReadSignals(c, &s); err != nil {
		return h.flash(c, "No se pudieron leer los filtros", "error")
	}

	page := s.OrderPage + 1
	if page < 2 {
		page = 2
	}

	resp, err := h.orderUseCase.ListAll(s.OrderStatus, page, webOrderPageSize)
	if err != nil {
		return h.flash(c, err.Error(), "error")
	}

	rows, err := h.orderRowsHTML(resp.Data)
	if err != nil {
		return h.flash(c, err.Error(), "error")
	}
	more, err := h.orderLoadMoreHTML(page, resp.Total)
	if err != nil {
		return h.flash(c, err.Error(), "error")
	}
	count, err := h.orderCountHTML(resp.Total)
	if err != nil {
		return h.flash(c, err.Error(), "error")
	}

	return webdatastar.Stream(c, func(sse *ds.ServerSentEventGenerator) error {
		if len(resp.Data) > 0 {
			if err := sse.PatchElements(
				rows,
				ds.WithSelector("#order-list"),
				ds.WithMode(ds.ElementPatchModeAppend),
			); err != nil {
				return err
			}
		}
		if err := sse.PatchElements(more); err != nil {
			return err
		}
		if err := sse.PatchElements(count); err != nil {
			return err
		}
		return sse.MarshalAndPatchSignals(map[string]any{"orderPage": page})
	})
}

// UpdateStatus cambia el estado de una orden desde el modal del panel.
// Responde JSON para que el script del modal actualice el badge sin recargar.
func (h *WebHandler) UpdateStatus(c fiber.Ctx) error {
	if !isAdmin(c) {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error":   "forbidden",
			"message": "Se requiere rol de administrador",
		})
	}

	id, err := strconv.ParseUint(c.FormValue("orderId"), 10, 32)
	if err != nil || id == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "invalid_order_id",
			"message": "El ID de la orden no es válido",
		})
	}

	status := c.FormValue("status")
	validStatuses := map[string]bool{
		"pending": true, "paid": true, "shipped": true,
		"delivered": true, "cancelled": true,
	}
	if !validStatuses[status] {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "invalid_status",
			"message": "El estado debe ser pending, paid, shipped, delivered o cancelled",
		})
	}

	order, err := h.orderUseCase.UpdateStatus(uint(id), status)
	if err != nil {
		if err.Error() == "order not found" {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error":   "order_not_found",
				"message": "La orden no existe",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "update_failed",
			"message": err.Error(),
		})
	}

	badge, err := h.orderStatusBadgeHTML(order)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "render_failed",
			"message": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"id":      order.ID,
		"status":  order.Status,
		"badge":   badge,
		"message": "Estado de la orden actualizado",
	})
}

// CreateProduct crea un producto a partir de las señales de Datastar.
func (h *WebHandler) CreateProduct(c fiber.Ctx) error {
	if !isAdmin(c) {
		return h.flash(c, "Se requiere rol de administrador", "error")
	}

	var s webSignals
	if err := webdatastar.ReadSignals(c, &s); err != nil {
		return h.flash(c, "Datos del producto inválidos", "error")
	}

	newCategory := s.NewCategory
	if newCategory == "" {
		newCategory = s.Category
	}
	categoryID := parseUintString(s.CategoryID)
	if s.Name == "" || (categoryID == 0 && newCategory == "") || s.Price <= 0 || s.Stock < 0 {
		return h.flash(c, "Nombre y categoría son obligatorios; el precio debe ser mayor que 0", "error")
	}

	if _, err := h.productUseCase.Create(&dto.ProductRequest{
		Name:        s.Name,
		Description: s.Description,
		Price:       s.Price,
		Stock:       s.Stock,
		CategoryID:  categoryID,
		Category:    newCategory,
		ImageURL:    s.ImageURL,
	}); err != nil {
		return h.flash(c, err.Error(), "error")
	}

	// Refrescar el catálogo respetando los filtros activos.
	resp, err := h.productUseCase.GetByName(s.SearchName, parseUintString(s.SearchCategory), 1, webPageSize)
	if err != nil {
		return h.flash(c, err.Error(), "error")
	}
	grid, err := h.gridHTML(resp.Data, true)
	if err != nil {
		return h.flash(c, err.Error(), "error")
	}
	more, err := h.loadMoreHTML(1, resp.Total)
	if err != nil {
		return h.flash(c, err.Error(), "error")
	}
	count, err := h.countHTML(resp.Total)
	if err != nil {
		return h.flash(c, err.Error(), "error")
	}

	return webdatastar.Stream(c, func(sse *ds.ServerSentEventGenerator) error {
		if err := sse.PatchElements(grid); err != nil {
			return err
		}
		if err := sse.PatchElements(more); err != nil {
			return err
		}
		if err := sse.PatchElements(count); err != nil {
			return err
		}
		if err := sse.MarshalAndPatchSignals(map[string]any{
			"name": "", "description": "", "price": 0, "stock": 0, "category": "", "categoryId": "",
			"newCategory": "", "imageUrl": "", "page": 1,
		}); err != nil {
			return err
		}
		if err := sse.PatchElements(`<div id="image-preview"></div>`); err != nil {
			return err
		}
		return sse.PatchElements(alertHTML("flash", "Producto creado correctamente", "success"))
	})
}

// DeleteProduct elimina un producto y refresca el grid con los filtros activos.
func (h *WebHandler) DeleteProduct(c fiber.Ctx) error {
	if !isAdmin(c) {
		return h.flash(c, "Se requiere rol de administrador", "error")
	}

	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return h.flash(c, "ID de producto inválido", "error")
	}

	// Las señales llegan por query en las peticiones DELETE de Datastar.
	var s webSignals
	if err := webdatastar.ReadSignals(c, &s); err != nil {
		s = webSignals{}
	}

	if err := h.productUseCase.Delete(uint(id)); err != nil {
		return h.flash(c, err.Error(), "error")
	}

	resp, err := h.productUseCase.GetByName(s.SearchName, parseUintString(s.SearchCategory), 1, webPageSize)
	if err != nil {
		return h.flash(c, err.Error(), "error")
	}
	grid, err := h.gridHTML(resp.Data, true)
	if err != nil {
		return h.flash(c, err.Error(), "error")
	}
	more, err := h.loadMoreHTML(1, resp.Total)
	if err != nil {
		return h.flash(c, err.Error(), "error")
	}
	count, err := h.countHTML(resp.Total)
	if err != nil {
		return h.flash(c, err.Error(), "error")
	}

	return webdatastar.Stream(c, func(sse *ds.ServerSentEventGenerator) error {
		if err := sse.PatchElements(grid); err != nil {
			return err
		}
		if err := sse.PatchElements(more); err != nil {
			return err
		}
		if err := sse.PatchElements(count); err != nil {
			return err
		}
		if err := sse.MarshalAndPatchSignals(map[string]any{"page": 1}); err != nil {
			return err
		}
		return sse.PatchElements(alertHTML("flash", "Producto eliminado", "success"))
	})
}

// UploadImage guarda la imagen del formulario y actualiza la vista previa.
func (h *WebHandler) UploadImage(c fiber.Ctx) error {
	if !isAdmin(c) {
		return h.flash(c, "Se requiere rol de administrador", "error")
	}

	file, err := c.FormFile("image")
	if err != nil {
		return h.flash(c, "Selecciona una imagen PNG o JPG", "error")
	}

	imageURL, err := upload.SaveImage(file, h.uploadConfig)
	if err != nil {
		return h.flash(c, err.Error(), "error")
	}

	preview := fmt.Sprintf(
		`<div id="image-preview"><img src="%s" alt="Vista previa" class="h-36 w-full rounded-lg border border-white/10 object-cover"></div>`,
		html.EscapeString(imageURL),
	)

	return webdatastar.Stream(c, func(sse *ds.ServerSentEventGenerator) error {
		if err := sse.MarshalAndPatchSignals(map[string]any{"imageUrl": imageURL}); err != nil {
			return err
		}
		if err := sse.PatchElements(preview); err != nil {
			return err
		}
		return sse.PatchElements(alertHTML("flash", "Imagen subida correctamente", "success"))
	})
}

// gridHTML renderiza el grid completo de productos.
func (h *WebHandler) gridHTML(products []dto.ProductResponse, admin bool) (string, error) {
	return h.renderPartial("partials/product_grid", fiber.Map{
		"Products": products,
		"IsAdmin":  admin,
	})
}

// cardsHTML renderiza solo las tarjetas para la carga incremental.
func (h *WebHandler) cardsHTML(products []dto.ProductResponse, admin bool) (string, error) {
	return h.renderPartial("partials/product_cards", fiber.Map{
		"Products": products,
		"IsAdmin":  admin,
	})
}

// loadMoreHTML renderiza el control de "Cargar más" de productos.
func (h *WebHandler) loadMoreHTML(page int, total int64) (string, error) {
	return h.renderPartial("partials/load_more", fiber.Map{
		"HasMore": hasMore(page, webPageSize, total),
		"Shown":   shownCount(page, webPageSize, total),
		"Total":   total,
	})
}

// countHTML renderiza el contador de productos del encabezado.
func (h *WebHandler) countHTML(total int64) (string, error) {
	return h.renderPartial("partials/product_count", fiber.Map{
		"Total": total,
	})
}

// userListHTML renderiza el contenedor completo de usuarios.
func (h *WebHandler) userListHTML(users []dto.UserWithOrderCountResponse) (string, error) {
	return h.renderPartial("partials/user_list", fiber.Map{
		"Users": users,
	})
}

// userRowsHTML renderiza solo las filas de usuarios para la carga incremental.
func (h *WebHandler) userRowsHTML(users []dto.UserWithOrderCountResponse) (string, error) {
	return h.renderPartial("partials/user_rows", fiber.Map{
		"Users": users,
	})
}

// userLoadMoreHTML renderiza el control de "Cargar más" de usuarios.
func (h *WebHandler) userLoadMoreHTML(page int, total int64) (string, error) {
	return h.renderPartial("partials/user_load_more", fiber.Map{
		"HasMore": hasMore(page, webUserPageSize, total),
		"Shown":   shownCount(page, webUserPageSize, total),
		"Total":   total,
	})
}

// userCountHTML renderiza el contador de usuarios del encabezado.
func (h *WebHandler) userCountHTML(total int64) (string, error) {
	return h.renderPartial("partials/user_count", fiber.Map{
		"Total": total,
	})
}

// orderListHTML renderiza el contenedor completo de órdenes.
func (h *WebHandler) orderListHTML(orders []dto.OrderResponse) (string, error) {
	return h.renderPartial("partials/order_list", fiber.Map{
		"Orders": orders,
	})
}

// orderRowsHTML renderiza solo las filas de órdenes para la carga incremental.
func (h *WebHandler) orderRowsHTML(orders []dto.OrderResponse) (string, error) {
	return h.renderPartial("partials/order_rows", fiber.Map{
		"Orders": orders,
	})
}

// orderLoadMoreHTML renderiza el control de "Cargar más" de órdenes.
func (h *WebHandler) orderLoadMoreHTML(page int, total int64) (string, error) {
	return h.renderPartial("partials/order_load_more", fiber.Map{
		"HasMore": hasMore(page, webOrderPageSize, total),
		"Shown":   shownCount(page, webOrderPageSize, total),
		"Total":   total,
	})
}

// orderStatusBadgeHTML renderiza el badge actualizado de una orden.
func (h *WebHandler) orderStatusBadgeHTML(order *dto.OrderResponse) (string, error) {
	return h.renderPartial("partials/order_status_badge", fiber.Map{
		"ID":     order.ID,
		"Status": order.Status,
	})
}

// orderCountHTML renderiza el contador de órdenes del encabezado.
func (h *WebHandler) orderCountHTML(total int64) (string, error) {
	return h.renderPartial("partials/order_count", fiber.Map{
		"Total": total,
	})
}

// renderPartial ejecuta una plantilla y retorna su HTML.
func (h *WebHandler) renderPartial(name string, data fiber.Map) (string, error) {
	var buf bytes.Buffer
	if err := h.views.Render(&buf, name, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// hasMore indica si existe una página posterior a la indicada.
func hasMore(page, pageSize int, total int64) bool {
	return int64(page*pageSize) < total
}

// shownCount calcula cuántos elementos se han mostrado hasta la página dada.
func shownCount(page, pageSize int, total int64) int64 {
	shown := int64(page * pageSize)
	if shown > total {
		return total
	}
	return shown
}

// flash envía un mensaje como parche SSE.
func (h *WebHandler) flash(c fiber.Ctx, message, kind string) error {
	return webdatastar.Stream(c, func(sse *ds.ServerSentEventGenerator) error {
		return sse.PatchElements(alertHTML("flash", message, kind))
	})
}

// alertHTML construye un aviso con el mismo id para que Datastar lo morfee.
func alertHTML(id, message, kind string) string {
	classes := "rounded-xl border px-4 py-3 text-sm font-medium"
	if kind == "success" {
		classes += " border-emerald-500/30 bg-emerald-500/10 text-emerald-300"
	} else {
		classes += " border-rose-500/30 bg-rose-500/10 text-rose-300"
	}
	return fmt.Sprintf(`<div id="%s" class="%s">%s</div>`, id, classes, html.EscapeString(message))
}

// isAdmin indica si la sesión actual tiene rol de administrador.
func isAdmin(c fiber.Ctx) bool {
	role, _ := c.Locals("role").(string)
	return role == "admin"
}

// parseUintString convierte una señal de Datastar en uint, devolviendo 0 si
// el valor no es un número válido (por ejemplo, un filtro de texto antiguo).
func parseUintString(value string) uint {
	id, err := strconv.ParseUint(value, 10, 32)
	if err != nil {
		return 0
	}
	return uint(id)
}
