package handler

import (
	"bytes"
	"errors"
	"html"
	"strconv"
	"strings"

	"github.com/cleanarch/ecommerce-api/delivery/http/dto"
	webdatastar "github.com/cleanarch/ecommerce-api/pkg/datastar"
	"github.com/cleanarch/ecommerce-api/usecase"
	"github.com/gofiber/fiber/v3"
	ds "github.com/starfederation/datastar-go/datastar"
)

// storePageSize es la cantidad de productos por página de la tienda pública.
const storePageSize = 8

// StoreHandler sirve la tienda pública inspirada en FreshCart: catálogo,
// carrito en el navegador, autenticación de clientes y checkout.
type StoreHandler struct {
	productUseCase  *usecase.ProductUseCase
	categoryUseCase *usecase.CategoryUseCase
	authUseCase     *usecase.AuthUseCase
	orderUseCase    *usecase.OrderUseCase
	cartUseCase     *usecase.CartUseCase
	views           fiber.Views
}

// NewStoreHandler crea una nueva instancia de StoreHandler.
func NewStoreHandler(
	productUseCase *usecase.ProductUseCase,
	categoryUseCase *usecase.CategoryUseCase,
	authUseCase *usecase.AuthUseCase,
	orderUseCase *usecase.OrderUseCase,
	cartUseCase *usecase.CartUseCase,
	views fiber.Views,
) *StoreHandler {
	return &StoreHandler{
		productUseCase:  productUseCase,
		categoryUseCase: categoryUseCase,
		authUseCase:     authUseCase,
		orderUseCase:    orderUseCase,
		cartUseCase:     cartUseCase,
		views:           views,
	}
}

// storeSignals representa las señales de Datastar usadas por el catálogo.
type storeSignals struct {
	SearchName   string `json:"searchName"`
	CategoryID   string `json:"categoryId"`
	CategorySlug string `json:"categorySlug"`
	Page         int    `json:"page"`
}

// Home renderiza la portada con el catálogo inicial y las categorías.
func (h *StoreHandler) Home(c fiber.Ctx) error {
	name := c.Query("name", "")
	categoryID := parseUintQuery(c, "category_id")

	resp, err := h.productUseCase.GetByName(name, categoryID, 1, storePageSize)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}

	categories, err := h.categoryUseCase.List()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}

	return h.render(c, "shop/index", fiber.Map{
		"Title":      "FreshCart · Tienda",
		"Email":      c.Locals("email"),
		"Products":   resp.Data,
		"Categories": categories,
		"SearchName": name,
		"CategoryID": categoryID,
		"Total":      resp.Total,
		"HasMore":    hasMore(1, storePageSize, resp.Total),
		"Shown":      shownCount(1, storePageSize, resp.Total),
		"MoreURL":    "/shop/products/more",
	})
}

// CategoryPage renderiza la vista de productos filtrados por categoría.
func (h *StoreHandler) CategoryPage(c fiber.Ctx) error {
	slug := c.Params("slug")
	category, err := h.categoryUseCase.GetBySlug(slug)
	if err != nil {
		return c.Status(fiber.StatusNotFound).SendString("Categoría no encontrada")
	}

	resp, err := h.productUseCase.ListByCategorySlug(slug, 1, storePageSize)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}

	categories, err := h.categoryUseCase.List()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}

	return h.render(c, "shop/category", fiber.Map{
		"Title":          "FreshCart · " + category.Name,
		"Email":          c.Locals("email"),
		"Products":       resp.Data,
		"Categories":     categories,
		"ActiveCategory": category,
		"SearchName":     "",
		"CategoryID":     category.ID,
		"Total":          resp.Total,
		"HasMore":        hasMore(1, storePageSize, resp.Total),
		"Shown":          shownCount(1, storePageSize, resp.Total),
		"MoreURL":        "/shop/category/" + slug + "/products/more",
	})
}

// Products aplica filtros al catálogo y reinicia la paginación.
func (h *StoreHandler) Products(c fiber.Ctx) error {
	return h.streamProducts(c, false, "")
}

// ProductsMore agrega la siguiente página de productos al grid existente.
func (h *StoreHandler) ProductsMore(c fiber.Ctx) error {
	return h.streamProducts(c, true, "")
}

// CategoryProducts filtra productos dentro de una categoría.
func (h *StoreHandler) CategoryProducts(c fiber.Ctx) error {
	return h.streamProducts(c, false, c.Params("slug"))
}

// CategoryProductsMore carga más productos dentro de una categoría.
func (h *StoreHandler) CategoryProductsMore(c fiber.Ctx) error {
	return h.streamProducts(c, true, c.Params("slug"))
}

// streamProducts concentra el streaming SSE de búsqueda y carga incremental.
func (h *StoreHandler) streamProducts(c fiber.Ctx, loadMore bool, slug string) error {
	var s storeSignals
	if err := webdatastar.ReadSignals(c, &s); err != nil {
		return h.flash(c, "shop-filter-error", "No se pudieron leer los filtros")
	}

	page := 1
	if loadMore {
		page = s.Page + 1
		if page < 2 {
			page = 2
		}
	}

	var (
		resp *dto.ProductListResponse
		err  error
	)
	if slug != "" {
		resp, err = h.productUseCase.ListByCategorySlug(slug, page, storePageSize)
	} else {
		resp, err = h.productUseCase.GetByName(s.SearchName, parseUintString(s.CategoryID), page, storePageSize)
	}
	if err != nil {
		return h.flash(c, "shop-filter-error", err.Error())
	}

	var grid, cards string
	if loadMore {
		cards, err = h.cardsHTML(resp.Data)
	} else {
		grid, err = h.gridHTML(resp.Data)
	}
	if err != nil {
		return h.flash(c, "shop-filter-error", err.Error())
	}

	moreURL := "/shop/products/more"
	if slug != "" {
		moreURL = "/shop/category/" + slug + "/products/more"
	}
	more, err := h.loadMoreHTML(page, resp.Total, moreURL)
	if err != nil {
		return h.flash(c, "shop-filter-error", err.Error())
	}

	return webdatastar.Stream(c, func(sse *ds.ServerSentEventGenerator) error {
		if loadMore {
			if len(resp.Data) > 0 {
				if err := sse.PatchElements(cards, ds.WithSelector("#shop-product-grid"), ds.WithMode(ds.ElementPatchModeAppend)); err != nil {
					return err
				}
			}
		} else if err := sse.PatchElements(grid); err != nil {
			return err
		}
		if err := sse.PatchElements(more); err != nil {
			return err
		}
		return sse.MarshalAndPatchSignals(map[string]any{"page": page})
	})
}

// CartPage renderiza la vista del carrito. Los productos viven en localStorage
// y el JavaScript del layout se encarga de pintarlos.
func (h *StoreHandler) CartPage(c fiber.Ctx) error {
	return h.render(c, "shop/cart", fiber.Map{
		"Title": "Tu carrito",
		"Email": c.Locals("email"),
	})
}

// FavoritesPage renderiza la vista de favoritos (el contenido lo maneja el navegador).
func (h *StoreHandler) FavoritesPage(c fiber.Ctx) error {
	return h.render(c, "shop/favorites", fiber.Map{
		"Title": "Mis favoritos",
		"Email": c.Locals("email"),
	})
}

// AddCartItem valida una operación de agregar al carrito contra el stock real.
func (h *StoreHandler) AddCartItem(c fiber.Ctx) error {
	var req dto.CartValidationRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid_payload", "message": "Payload inválido"})
	}
	resp, err := h.cartUseCase.ValidateAdd(req.ProductID, req.Quantity, req.CurrentQuantity)
	if err != nil {
		return h.cartError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(resp)
}

// UpdateCartItem valida una cantidad absoluta en el carrito contra el stock real.
func (h *StoreHandler) UpdateCartItem(c fiber.Ctx) error {
	productID, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid_product_id", "message": "ID de producto inválido"})
	}
	var req dto.CartValidationRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid_payload", "message": "Payload inválido"})
	}
	resp, err := h.cartUseCase.ValidateSet(uint(productID), req.Quantity)
	if err != nil {
		return h.cartError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(resp)
}

func (h *StoreHandler) cartError(c fiber.Ctx, err error) error {
	var stockErr *usecase.InsufficientStockError
	if errors.As(err, &stockErr) {
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{
			"error":           "insufficient_stock",
			"message":         stockErr.Error(),
			"available_stock": stockErr.Available,
			"requested":       stockErr.Requested,
		})
	}
	if err.Error() == "product not found" {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "product_not_found", "message": err.Error()})
	}
	return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "cart_validation_failed", "message": err.Error()})
}

// LoginPage renderiza el formulario de ingreso de la tienda.
func (h *StoreHandler) LoginPage(c fiber.Ctx) error {
	return h.render(c, "shop/login", fiber.Map{
		"Title": "Ingresar",
		"Email": c.Locals("email"),
		"Next":  safeRedirect(c.Query("next", "")),
	})
}

// Login autentica al cliente y guarda el JWT en una cookie HttpOnly.
func (h *StoreHandler) Login(c fiber.Ctx) error {
	email := c.FormValue("email")
	password := c.FormValue("password")
	next := safeRedirect(c.FormValue("next"))

	resp, err := h.authUseCase.Login(&dto.LoginRequest{Email: email, Password: password})
	if err != nil {
		return h.flash(c, "shop-auth-error", "Credenciales inválidas")
	}

	h.setSessionCookie(c, resp.Token)
	return webdatastar.Stream(c, func(sse *ds.ServerSentEventGenerator) error {
		return sse.Redirect(next)
	})
}

// RegisterPage renderiza el formulario de registro de clientes.
func (h *StoreHandler) RegisterPage(c fiber.Ctx) error {
	return h.render(c, "shop/register", fiber.Map{
		"Title": "Crear cuenta",
		"Email": c.Locals("email"),
		"Next":  safeRedirect(c.Query("next", "")),
	})
}

// Register crea un cliente y lo deja autenticado para poder hacer checkout.
func (h *StoreHandler) Register(c fiber.Ctx) error {
	email := c.FormValue("email")
	password := c.FormValue("password")
	next := safeRedirect(c.FormValue("next"))

	_, err := h.authUseCase.Register(&dto.RegisterRequest{
		Name:     c.FormValue("name"),
		Email:    email,
		Password: password,
	})
	if err != nil {
		return h.flash(c, "shop-auth-error", "No se pudo registrar: "+err.Error())
	}

	login, err := h.authUseCase.Login(&dto.LoginRequest{Email: email, Password: password})
	if err != nil {
		return h.flash(c, "shop-auth-error", "No se pudo iniciar sesión")
	}

	h.setSessionCookie(c, login.Token)
	return webdatastar.Stream(c, func(sse *ds.ServerSentEventGenerator) error {
		return sse.Redirect(next)
	})
}

// Logout elimina la cookie de sesión de la tienda.
func (h *StoreHandler) Logout(c fiber.Ctx) error {
	c.ClearCookie("access_token")
	return c.Redirect().To("/shop")
}

// Checkout crea una orden a partir del carrito recibido en JSON. Reutiliza el
// caso de uso de órdenes para validar stock y descontarlo transaccionalmente.
func (h *StoreHandler) Checkout(c fiber.Ctx) error {
	var req dto.OrderRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "invalid_payload",
			"message": "El carrito no tiene un formato válido",
		})
	}

	if len(req.Items) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "empty_cart",
			"message": "El carrito está vacío",
		})
	}

	for _, item := range req.Items {
		if item.ProductID == 0 || item.Quantity <= 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error":   "invalid_item",
				"message": "Cada producto debe tener ID y cantidad positiva",
			})
		}
	}

	userID, ok := c.Locals("user_id").(uint)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error":   "unauthorized",
			"message": "inicia sesión para continuar",
		})
	}

	order, err := h.orderUseCase.Create(userID, &req)
	if err != nil {
		var stockErr *usecase.InsufficientStockError
		if errors.As(err, &stockErr) {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{
				"error":           "insufficient_stock",
				"message":         stockErr.Error(),
				"available_stock": stockErr.Available,
				"requested":       stockErr.Requested,
			})
		}
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "checkout_failed",
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(dto.CheckoutResponse{
		OrderID: order.ID,
		Total:   order.Total,
		Status:  order.Status,
	})
}

// Orders muestra el historial de compras del cliente autenticado.
func (h *StoreHandler) Orders(c fiber.Ctx) error {
	userID, _ := c.Locals("user_id").(uint)
	orders, err := h.orderUseCase.ListByUser(userID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}

	return h.render(c, "shop/orders", fiber.Map{
		"Title":   "Mis pedidos",
		"Email":   c.Locals("email"),
		"Orders":  orders,
		"Success": c.Query("success", ""),
	})
}

func (h *StoreHandler) render(c fiber.Ctx, name string, data fiber.Map) error {
	return c.Render(name, data, "layouts/store")
}

func (h *StoreHandler) renderPartial(name string, data fiber.Map) (string, error) {
	var buf bytes.Buffer
	if err := h.views.Render(&buf, name, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func (h *StoreHandler) gridHTML(products []dto.ProductResponse) (string, error) {
	return h.renderPartial("partials/shop_product_grid", fiber.Map{"Products": products})
}

func (h *StoreHandler) cardsHTML(products []dto.ProductResponse) (string, error) {
	return h.renderPartial("partials/shop_product_cards", fiber.Map{"Products": products})
}

func (h *StoreHandler) loadMoreHTML(page int, total int64, moreURL string) (string, error) {
	return h.renderPartial("partials/shop_load_more", fiber.Map{
		"HasMore": hasMore(page, storePageSize, total),
		"Shown":   shownCount(page, storePageSize, total),
		"Total":   total,
		"MoreURL": moreURL,
	})
}

func (h *StoreHandler) flash(c fiber.Ctx, id, message string) error {
	fragment := "<div id=\"" + id + "\" class=\"alert alert-error\">" + html.EscapeString(message) + "</div>"
	return webdatastar.Stream(c, func(sse *ds.ServerSentEventGenerator) error {
		return sse.PatchElements(fragment)
	})
}

func (h *StoreHandler) setSessionCookie(c fiber.Ctx, token string) {
	c.Cookie(&fiber.Cookie{
		Name:     "access_token",
		Value:    token,
		Path:     "/",
		HTTPOnly: true,
		SameSite: "Lax",
		MaxAge:   86400,
	})
}

func safeRedirect(next string) string {
	if next == "" || !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") ||
		strings.Contains(next, "\\") || strings.Contains(next, "/login") {
		return "/shop"
	}
	return next
}

func parseUintQuery(c fiber.Ctx, key string) uint {
	v, _ := strconv.ParseUint(c.Query(key, "0"), 10, 32)
	return uint(v)
}
