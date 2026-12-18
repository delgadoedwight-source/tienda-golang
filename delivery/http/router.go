package http

import (
	"github.com/cleanarch/ecommerce-api/delivery/http/handler"
	"github.com/cleanarch/ecommerce-api/delivery/http/middleware"
	"github.com/cleanarch/ecommerce-api/pkg/jwt"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/static"
)

// Router configura todas las rutas de la API.
type Router struct {
	app             *fiber.App
	authHandler     *handler.AuthHandler
	productHandler  *handler.ProductHandler
	categoryHandler *handler.CategoryHandler
	orderHandler    *handler.OrderHandler
	uploadHandler   *handler.UploadHandler
	webHandler      *handler.WebHandler
	storeHandler    *handler.StoreHandler
	googleHandler   *handler.GoogleAuthHandler
	jwtManager      *jwt.Manager
}

// NewRouter crea y configura el enrutador con todas las dependencias.
func NewRouter(
	views fiber.Views,
	authHandler *handler.AuthHandler,
	productHandler *handler.ProductHandler,
	categoryHandler *handler.CategoryHandler,
	orderHandler *handler.OrderHandler,
	uploadHandler *handler.UploadHandler,
	webHandler *handler.WebHandler,
	storeHandler *handler.StoreHandler,
	googleHandler *handler.GoogleAuthHandler,
	jwtManager *jwt.Manager,
) *Router {
	return &Router{
		app:             fiber.New(fiber.Config{Views: views}),
		authHandler:     authHandler,
		productHandler:  productHandler,
		categoryHandler: categoryHandler,
		orderHandler:    orderHandler,
		uploadHandler:   uploadHandler,
		webHandler:      webHandler,
		storeHandler:    storeHandler,
		googleHandler:   googleHandler,
		jwtManager:      jwtManager,
	}
}

// RegisterRoutes registra todos los endpoints de la aplicación.
func (r *Router) RegisterRoutes() {
	// cors
	r.app.Use(cors.New(cors.Config{
		AllowOrigins: []string{"http://localhost:3000", "http://localhost:54180", "http://api.ecommerce-api.kiri.local"},
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Content-Type", "Accept", "Authorization"},
	}))
	// Documentación OpenAPI / Swagger UI (go-swagger)
	RegisterDocs(r.app)

	// Servir archivos estáticos de imágenes (simulando bucket/disco)
	r.app.Get("/uploads/*", static.New("./uploads"))

	// Rate limiting global
	r.app.Use(middleware.GlobalRateLimit(100))

	// Health check
	r.app.Get("/health", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	// Interfaz gráfica (Fiber HTML templates + Datastar + Tailwind)
	r.registerWebRoutes()

	// Versión de la API
	api := r.app.Group("/api/v1")

	// Rutas públicas de autenticación con rate limiting por ruta
	auth := api.Group("/auth", middleware.RouteRateLimit(10))
	auth.Post("/register", r.authHandler.Register)
	auth.Post("/login", r.authHandler.Login)

	// Alias en la raíz para la autenticación híbrida (/auth/...).
	rootAuth := r.app.Group("/auth", middleware.RouteRateLimit(10))
	rootAuth.Post("/register", r.authHandler.Register)
	rootAuth.Post("/login", r.authHandler.Login)
	if r.googleHandler != nil {
		rootAuth.Get("/google/login", r.googleHandler.Login)
		rootAuth.Get("/google/callback", r.googleHandler.Callback)
	}

	// Rutas públicas de productos y categorías (lectura)
	productsPublic := api.Group("/products", middleware.RouteRateLimit(60))
	productsPublic.Get("/", r.productHandler.List)
	productsPublic.Get("/:id", r.productHandler.GetByID)

	categoriesPublic := api.Group("/categories", middleware.RouteRateLimit(60))
	if r.categoryHandler != nil {
		categoriesPublic.Get("/", r.categoryHandler.List)
	}

	// Rutas protegidas
	protected := api.Group("", middleware.AuthMiddleware(r.jwtManager))

	// Productos: escritura solo para administradores
	admin := protected.Group("/products", middleware.AdminOnly())
	admin.Post("/", r.productHandler.Create)
	admin.Put("/:id", r.productHandler.Update)
	admin.Delete("/:id", r.productHandler.Delete)
	if r.uploadHandler != nil {
		admin.Post("/upload-image", r.uploadHandler.UploadProductImage)
	}
	if r.categoryHandler != nil {
		protected.Post("/categories", middleware.AdminOnly(), r.categoryHandler.Create)
	}

	// Órdenes: requieren autenticación
	protected.Post("/orders", r.orderHandler.Create)
	protected.Get("/orders", r.orderHandler.List)
	protected.Get("/orders/:id", r.orderHandler.GetByID)

	// Actualización de estado de órdenes: solo administradores
	protected.Patch("/orders/:id/status", middleware.AdminOnly(), r.orderHandler.UpdateStatus)
}

// registerWebRoutes monta la interfaz gráfica si fue configurada.
func (r *Router) registerWebRoutes() {
	if r.webHandler == nil && r.storeHandler == nil {
		return
	}

	// La raíz lleva a la tienda pública; el panel sigue disponible en /ui.
	r.app.Get("/", func(c fiber.Ctx) error {
		return c.Redirect().To("/shop")
	})

	// Tienda pública FreshCart
	r.registerStoreRoutes()

	if r.webHandler == nil {
		return
	}

	// Acceso público: formulario de login
	r.app.Get("/ui/login", r.webHandler.LoginPage)
	r.app.Post("/ui/login", r.webHandler.Login)
	r.app.Get("/ui/logout", r.webHandler.Logout)

	// Panel protegido por sesión (cookie HttpOnly o Bearer)
	ui := r.app.Group("/ui", middleware.WebAuthMiddleware(r.jwtManager))
	ui.Get("/", r.webHandler.Index)
	ui.Get("/products/more", r.webHandler.LoadMore)
	ui.Get("/products", r.webHandler.ProductGrid)
	ui.Post("/products", r.webHandler.CreateProduct)
	ui.Delete("/products/:id", r.webHandler.DeleteProduct)
	ui.Get("/users/more", r.webHandler.UsersMore)
	ui.Get("/users", r.webHandler.Users)
	ui.Get("/orders/more", r.webHandler.OrdersMore)
	ui.Get("/orders", r.webHandler.Orders)
	ui.Post("/orders/status", r.webHandler.UpdateStatus)
	ui.Post("/upload", r.webHandler.UploadImage)
}

// registerStoreRoutes monta la tienda pública. El grupo base hidrata la sesión
// de forma opcional; checkout y pedidos exigen autenticación.
func (r *Router) registerStoreRoutes() {
	if r.storeHandler == nil {
		return
	}

	shop := r.app.Group("/shop", middleware.OptionalStoreAuth(r.jwtManager))
	shop.Get("/", r.storeHandler.Home)
	shop.Get("/products", r.storeHandler.Products)
	shop.Get("/products/more", r.storeHandler.ProductsMore)
	shop.Get("/category/:slug", r.storeHandler.CategoryPage)
	shop.Get("/category/:slug/products", r.storeHandler.CategoryProducts)
	shop.Get("/category/:slug/products/more", r.storeHandler.CategoryProductsMore)
	shop.Get("/cart", r.storeHandler.CartPage)
	shop.Get("/favorites", r.storeHandler.FavoritesPage)
	shop.Post("/cart/items", r.storeHandler.AddCartItem)
	shop.Patch("/cart/items/:id", r.storeHandler.UpdateCartItem)
	shop.Get("/login", r.storeHandler.LoginPage)
	shop.Post("/login", r.storeHandler.Login)
	shop.Get("/register", r.storeHandler.RegisterPage)
	shop.Post("/register", r.storeHandler.Register)
	shop.Get("/logout", r.storeHandler.Logout)

	protected := shop.Group("", middleware.StoreAuthMiddleware(r.jwtManager))
	protected.Post("/checkout", r.storeHandler.Checkout)
	protected.Get("/orders", r.storeHandler.Orders)
}

// App retorna la instancia de Fiber configurada.
func (r *Router) App() *fiber.App {
	return r.app
}
