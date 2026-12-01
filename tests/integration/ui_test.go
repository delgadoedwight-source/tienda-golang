package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/cleanarch/ecommerce-api/delivery/http/dto"
	"github.com/cleanarch/ecommerce-api/delivery/http/handler"
	"github.com/cleanarch/ecommerce-api/delivery/http/middleware"
	"github.com/cleanarch/ecommerce-api/entity"
	"github.com/cleanarch/ecommerce-api/pkg/jwt"
	"github.com/cleanarch/ecommerce-api/pkg/upload"
	"github.com/cleanarch/ecommerce-api/usecase"
	"github.com/cleanarch/ecommerce-api/web"
	"github.com/glebarez/sqlite"
	"github.com/gofiber/fiber/v3"
	templatehtml "github.com/gofiber/template/html/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// uiTestApp agrupa las dependencias de la interfaz gráfica para las pruebas.
type uiTestApp struct {
	app        *fiber.App
	db         *gorm.DB
	jwtManager *jwt.Manager
	authUC     *usecase.AuthUseCase
}

// setupUITestApp construye la app con las plantillas embebidas y el panel web.
func setupUITestApp(t *testing.T) *uiTestApp {
	t.Helper()

	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", strings.ReplaceAll(t.Name(), "/", "_"))
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&entity.User{}, &entity.Category{}, &entity.Product{}, &entity.Order{}, &entity.OrderItem{}))
	t.Cleanup(func() {
		sqlDB, dbErr := db.DB()
		if dbErr == nil {
			_ = sqlDB.Close()
		}
	})

	jwtManager := newTestJWTManager()
	userRepo := newTestUserRepo(db)
	categoryRepo := newTestCategoryRepo(db)
	productRepo := newTestProductRepo(db)
	orderRepo := newTestOrderRepo(db)

	authUseCase := newTestAuthUseCase(userRepo, jwtManager)
	categoryUseCase := newTestCategoryUseCase(categoryRepo)
	productUseCase := newTestProductUseCase(productRepo, categoryRepo)
	orderUseCase := newTestOrderUseCase(orderRepo, productRepo)
	cartUseCase := newTestCartUseCase(productRepo)

	uploadConfig := upload.Config{UploadDir: t.TempDir(), BaseURL: ""}
	views := templatehtml.NewFileSystem(http.FS(web.Views()), ".html")
	webHandler := handler.NewWebHandler(productUseCase, categoryUseCase, authUseCase, orderUseCase, uploadConfig, views)
	storeHandler := handler.NewStoreHandler(productUseCase, categoryUseCase, authUseCase, orderUseCase, cartUseCase, views)

	app := fiber.New(fiber.Config{Views: views})

	// Tienda pública con el mismo esquema de sesión que el enrutador real.
	shop := app.Group("/shop", middleware.OptionalStoreAuth(jwtManager))
	shop.Get("/", storeHandler.Home)
	shop.Get("/products", storeHandler.Products)
	shop.Get("/products/more", storeHandler.ProductsMore)
	shop.Get("/category/:slug", storeHandler.CategoryPage)
	shop.Get("/category/:slug/products", storeHandler.CategoryProducts)
	shop.Get("/category/:slug/products/more", storeHandler.CategoryProductsMore)
	shop.Get("/cart", storeHandler.CartPage)
	shop.Post("/cart/items", storeHandler.AddCartItem)
	shop.Patch("/cart/items/:id", storeHandler.UpdateCartItem)
	shop.Get("/login", storeHandler.LoginPage)
	shop.Post("/login", storeHandler.Login)
	shop.Get("/register", storeHandler.RegisterPage)
	shop.Post("/register", storeHandler.Register)
	shop.Get("/logout", storeHandler.Logout)
	shopProtected := shop.Group("", middleware.StoreAuthMiddleware(jwtManager))
	shopProtected.Post("/checkout", storeHandler.Checkout)
	shopProtected.Get("/orders", storeHandler.Orders)

	app.Get("/ui/login", webHandler.LoginPage)
	app.Post("/ui/login", webHandler.Login)
	app.Get("/ui/logout", webHandler.Logout)

	ui := app.Group("/ui", middleware.WebAuthMiddleware(jwtManager))
	ui.Get("/", webHandler.Index)
	ui.Get("/products/more", webHandler.LoadMore)
	ui.Get("/products", webHandler.ProductGrid)
	ui.Post("/products", webHandler.CreateProduct)
	ui.Delete("/products/:id", webHandler.DeleteProduct)
	ui.Get("/users/more", webHandler.UsersMore)
	ui.Get("/users", webHandler.Users)
	ui.Get("/orders/more", webHandler.OrdersMore)
	ui.Get("/orders", webHandler.Orders)
	ui.Post("/orders/status", webHandler.UpdateStatus)
	ui.Post("/upload", webHandler.UploadImage)

	return &uiTestApp{app: app, db: db, jwtManager: jwtManager, authUC: authUseCase}
}

// createUser registra un usuario y opcionalmente lo promueve a administrador.
func (a *uiTestApp) createUser(t *testing.T, email, role string) {
	t.Helper()
	_, err := a.authUC.Register(&dto.RegisterRequest{
		Name:     "UI Test",
		Email:    email,
		Password: "password123",
	})
	require.NoError(t, err)

	if role == entity.RoleAdmin {
		require.NoError(t, a.db.Model(&entity.User{}).Where("email = ?", email).Update("role", role).Error)
	}
}

// createCategory crea una categoría de prueba.
func (a *uiTestApp) createCategory(t *testing.T, name string) *entity.Category {
	t.Helper()
	category := &entity.Category{Name: name, Slug: entity.Slugify(name)}
	require.NoError(t, a.db.Create(category).Error)
	return category
}

// createProduct crea un producto de prueba asociado a una categoría.
func (a *uiTestApp) createProduct(t *testing.T, name string, category *entity.Category, price float64, stock int) *entity.Product {
	t.Helper()
	product := &entity.Product{
		Name:       name,
		CategoryID: category.ID,
		Category:   category.Name,
		Price:      price,
		Stock:      stock,
	}
	require.NoError(t, a.db.Create(product).Error)
	return product
}

// loginWeb autentica al usuario en el panel y retorna la cookie de sesión.
func (a *uiTestApp) loginWeb(t *testing.T, email string) *http.Cookie {
	t.Helper()

	form := url.Values{}
	form.Set("email", email)
	form.Set("password", "password123")

	req, err := http.NewRequest(http.MethodPost, "http://localhost/ui/login", strings.NewReader(form.Encode()))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := a.app.Test(req, fiber.TestConfig{Timeout: 0})
	require.NoError(t, err)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)

	for _, cookie := range resp.Cookies() {
		if cookie.Name == middleware.AccessTokenCookie {
			return cookie
		}
	}
	t.Fatal("no se encontró la cookie de sesión")
	return nil
}

// doUIRequest ejecuta una petición autenticada mediante cookie.
func (a *uiTestApp) doUIRequest(t *testing.T, method, path string, body []byte, cookie *http.Cookie) *http.Response {
	t.Helper()

	req, err := http.NewRequest(method, "http://localhost"+path, bytes.NewReader(body))
	require.NoError(t, err)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Datastar-Request", "true")
	if cookie != nil {
		req.AddCookie(cookie)
	}

	resp, err := a.app.Test(req, fiber.TestConfig{Timeout: 0})
	require.NoError(t, err)
	return resp
}

// doUIFormRequest envía un formulario del panel con una cookie de sesión.
func doUIFormRequest(t *testing.T, a *uiTestApp, path string, form url.Values, cookie *http.Cookie) *http.Response {
	t.Helper()

	req, err := http.NewRequest(http.MethodPost, "http://localhost"+path, strings.NewReader(form.Encode()))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	if cookie != nil {
		req.AddCookie(cookie)
	}

	resp, err := a.app.Test(req, fiber.TestConfig{Timeout: 0})
	require.NoError(t, err)
	return resp
}

// readBody devuelve el cuerpo completo de la respuesta.
func readBody(t *testing.T, resp *http.Response) string {
	t.Helper()
	var buf bytes.Buffer
	_, err := buf.ReadFrom(resp.Body)
	require.NoError(t, err)
	return buf.String()
}

// TestUI_RedirectsToLogin verifica que el panel exige autenticación.
func TestUI_RedirectsToLogin(t *testing.T) {
	a := setupUITestApp(t)

	req, err := http.NewRequest(http.MethodGet, "http://localhost/ui", nil)
	require.NoError(t, err)

	resp, err := a.app.Test(req, fiber.TestConfig{Timeout: 0})
	require.NoError(t, err)

	assert.Equal(t, fiber.StatusSeeOther, resp.StatusCode)
	assert.Equal(t, "/ui/login", resp.Header.Get("Location"))
}

// TestUI_DatastarUnauthenticatedRedirect verifica el redirect por SSE.
func TestUI_DatastarUnauthenticatedRedirect(t *testing.T) {
	a := setupUITestApp(t)

	resp := a.doUIRequest(t, http.MethodGet, "/ui/products", nil, nil)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Header.Get("Content-Type"), "text/event-stream")

	body := readBody(t, resp)
	assert.Contains(t, body, "datastar")
	assert.Contains(t, body, "/ui/login")
}

// TestUI_LoginAndProductFlow prueba login, render y creación de producto.
func TestUI_LoginAndProductFlow(t *testing.T) {
	a := setupUITestApp(t)
	a.createUser(t, "admin@ui.test", entity.RoleAdmin)

	cookie := a.loginWeb(t, "admin@ui.test")
	require.NotEmpty(t, cookie.Value)

	// Render del panel autenticado
	resp := a.doUIRequest(t, http.MethodGet, "/ui", nil, cookie)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)
	panel := readBody(t, resp)
	assert.Contains(t, panel, "Productos")
	assert.Contains(t, panel, "Nuevo producto")

	// Crear producto mediante señales de Datastar
	signals, err := json.Marshal(map[string]any{
		"name":        "Teclado UI",
		"description": "Creado desde el panel",
		"price":       49.99,
		"stock":       5,
		"category":    "perifericos",
		"imageUrl":    "",
	})
	require.NoError(t, err)

	resp = a.doUIRequest(t, http.MethodPost, "/ui/products", signals, cookie)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)
	assert.Contains(t, readBody(t, resp), "Teclado UI")

	// Filtro del catálogo por categoría (el panel usa el ID de la categoría).
	var category entity.Category
	require.NoError(t, a.db.Where("slug = ?", "perifericos").First(&category).Error)
	resp = a.doUIRequest(t, http.MethodGet,
		fmt.Sprintf(`/ui/products?datastar={"searchName":"","searchCategory":"%d"}`, category.ID), nil, cookie)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)
	assert.Contains(t, readBody(t, resp), "Teclado UI")
}

// TestUI_FilterByNameAndCategory prueba el filtro combinado de nombre y categoría.
func TestUI_FilterByNameAndCategory(t *testing.T) {
	a := setupUITestApp(t)
	a.createUser(t, "admin-filter@ui.test", entity.RoleAdmin)

	perifericos := a.createCategory(t, "perifericos")
	pantallas := a.createCategory(t, "pantallas")
	a.createProduct(t, "Teclado mecánico", perifericos, 49.99, 3)
	a.createProduct(t, "Teclado inalámbrico", perifericos, 59.99, 4)
	a.createProduct(t, "Monitor 4K", pantallas, 299.99, 2)

	cookie := a.loginWeb(t, "admin-filter@ui.test")

	resp := a.doUIRequest(t, http.MethodGet,
		fmt.Sprintf(`/ui/products?datastar={"searchName":"teclado","searchCategory":"%d"}`, perifericos.ID), nil, cookie)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)

	body := readBody(t, resp)
	assert.Contains(t, body, "Teclado mecánico")
	assert.Contains(t, body, "Teclado inalámbrico")
	assert.NotContains(t, body, "Monitor 4K")
}

// TestUI_LoadMorePagination prueba la carga incremental de productos.
func TestUI_LoadMorePagination(t *testing.T) {
	a := setupUITestApp(t)
	a.createUser(t, "admin-page@ui.test", entity.RoleAdmin)

	paginacion := a.createCategory(t, "paginacion")
	for i := 1; i <= 8; i++ {
		a.createProduct(t, fmt.Sprintf("Producto %d", i), paginacion, float64(i)*10, i)
	}

	cookie := a.loginWeb(t, "admin-page@ui.test")

	// Primera página: 6 productos y botón "Cargar más".
	resp := a.doUIRequest(t, http.MethodGet, `/ui/products?datastar={"searchName":"","searchCategory":"","page":1}`, nil, cookie)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)
	first := readBody(t, resp)
	assert.Contains(t, first, "Producto 8")
	assert.NotContains(t, first, "Producto 1")
	assert.Contains(t, first, "Cargar más productos")
	assert.Contains(t, first, "Mostrando 6 de 8")

	// Segunda página: se agregan los 2 restantes y desaparece el botón.
	resp = a.doUIRequest(t, http.MethodGet, `/ui/products/more?datastar={"searchName":"","searchCategory":"","page":1}`, nil, cookie)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)
	second := readBody(t, resp)
	assert.Contains(t, second, "Producto 2")
	assert.Contains(t, second, "Producto 1")
	assert.Contains(t, second, "Mostrando los 8 productos")
	assert.NotContains(t, second, "Cargar más productos")
}

// TestUI_CustomerIsReadOnly verifica que un cliente no puede crear productos.
func TestUI_CustomerIsReadOnly(t *testing.T) {
	a := setupUITestApp(t)
	a.createUser(t, "customer@ui.test", entity.RoleCustomer)

	cookie := a.loginWeb(t, "customer@ui.test")

	resp := a.doUIRequest(t, http.MethodGet, "/ui", nil, cookie)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)
	assert.Contains(t, readBody(t, resp), "Modo lectura")

	signals, err := json.Marshal(map[string]any{
		"name":     "No permitido",
		"price":    10,
		"category": "test",
	})
	require.NoError(t, err)

	resp = a.doUIRequest(t, http.MethodPost, "/ui/products", signals, cookie)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)
	assert.Contains(t, readBody(t, resp), "rol de administrador")
}

// TestUI_UsersFilterAndLoadMore prueba el filtro por nombre y la carga
// incremental de usuarios, incluyendo el conteo de órdenes.
func TestUI_UsersFilterAndLoadMore(t *testing.T) {
	a := setupUITestApp(t)
	a.createUser(t, "admin-users@ui.test", entity.RoleAdmin)
	require.NoError(t, a.db.Model(&entity.User{}).
		Where("email = ?", "admin-users@ui.test").
		Update("name", "Admin Principal").Error)

	for i := 1; i <= 7; i++ {
		email := fmt.Sprintf("pager%d@ui.test", i)
		a.createUser(t, email, entity.RoleCustomer)
		require.NoError(t, a.db.Model(&entity.User{}).
			Where("email = ?", email).
			Update("name", fmt.Sprintf("PagUser %d", i)).Error)
	}

	var firstUser entity.User
	require.NoError(t, a.db.Where("email = ?", "pager1@ui.test").First(&firstUser).Error)
	for i := 0; i < 3; i++ {
		require.NoError(t, a.db.Create(&entity.Order{
			UserID: firstUser.ID,
			Total:  25,
			Status: entity.OrderStatusPending,
		}).Error)
	}

	cookie := a.loginWeb(t, "admin-users@ui.test")

	resp := a.doUIRequest(t, http.MethodGet, `/ui/users?datastar={"userSearchName":"PagUser"}`, nil, cookie)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)

	first := readBody(t, resp)
	assert.Equal(t, 5, strings.Count(first, "PagUser"))
	assert.Contains(t, first, "PagUser 7")
	assert.Contains(t, first, "Mostrando 5 de 7")
	assert.Contains(t, first, "Cargar más usuarios")
	assert.NotContains(t, first, "Admin Principal")

	resp = a.doUIRequest(t, http.MethodGet, `/ui/users/more?datastar={"userSearchName":"PagUser","userPage":1}`, nil, cookie)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)

	second := readBody(t, resp)
	assert.Equal(t, 2, strings.Count(second, "PagUser"))
	assert.Contains(t, second, "PagUser 1")
	assert.Contains(t, second, "3 órdenes")
	assert.Contains(t, second, "Mostrando los 7 usuarios")
	assert.NotContains(t, second, "Cargar más usuarios")
}

// TestUI_OrdersFilterAndLoadMore prueba el filtro por estado y la carga
// incremental de órdenes.
func TestUI_OrdersFilterAndLoadMore(t *testing.T) {
	a := setupUITestApp(t)
	a.createUser(t, "admin-orders@ui.test", entity.RoleAdmin)
	a.createUser(t, "buyer@ui.test", entity.RoleCustomer)

	var buyer entity.User
	require.NoError(t, a.db.Where("email = ?", "buyer@ui.test").First(&buyer).Error)

	for i := 1; i <= 7; i++ {
		status := entity.OrderStatusPaid
		if i == 1 {
			status = entity.OrderStatusPending
		}
		require.NoError(t, a.db.Create(&entity.Order{
			UserID: buyer.ID,
			Total:  float64(i) * 10,
			Status: status,
		}).Error)
	}

	cookie := a.loginWeb(t, "admin-orders@ui.test")

	resp := a.doUIRequest(t, http.MethodGet, `/ui/orders?datastar={"orderStatus":"paid"}`, nil, cookie)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)

	first := readBody(t, resp)
	assert.Equal(t, 5, strings.Count(first, "data-order-modal-open=\""))
	assert.Contains(t, first, "buyer@ui.test")
	assert.Contains(t, first, "Mostrando 5 de 6")
	assert.Contains(t, first, "Cargar más órdenes")
	assert.NotContains(t, first, ">pending<")

	resp = a.doUIRequest(t, http.MethodGet, `/ui/orders/more?datastar={"orderStatus":"paid","orderPage":1}`, nil, cookie)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)

	second := readBody(t, resp)
	assert.Equal(t, 1, strings.Count(second, "data-order-modal-open=\""))
	assert.Contains(t, second, "Mostrando las 6 órdenes")
	assert.NotContains(t, second, "Cargar más órdenes")
}
