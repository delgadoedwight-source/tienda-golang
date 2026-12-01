package integration

import (
	"github.com/cleanarch/ecommerce-api/config"
	"github.com/cleanarch/ecommerce-api/delivery/http/handler"
	"github.com/cleanarch/ecommerce-api/domain"
	"github.com/cleanarch/ecommerce-api/pkg/jwt"
	"github.com/cleanarch/ecommerce-api/repository"
	"github.com/cleanarch/ecommerce-api/usecase"
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

// newTestUserRepo crea un repositorio de usuarios para pruebas.
func newTestUserRepo(db *gorm.DB) domain.UserRepository {
	return repository.NewUserRepository(db)
}

// newTestProductRepo crea un repositorio de productos para pruebas.
func newTestProductRepo(db *gorm.DB) domain.ProductRepository {
	return repository.NewProductRepository(db)
}

// newTestCategoryRepo crea un repositorio de categorías para pruebas.
func newTestCategoryRepo(db *gorm.DB) domain.CategoryRepository {
	return repository.NewCategoryRepository(db)
}

// newTestOrderRepo crea un repositorio de órdenes para pruebas.
func newTestOrderRepo(db *gorm.DB) domain.OrderRepository {
	return repository.NewOrderRepository(db)
}

// newTestJWTManager crea un manager JWT para pruebas.
func newTestJWTManager() *jwt.Manager {
	return jwt.NewManager("test-secret-key", 24)
}

// newTestAuthUseCase crea un caso de uso de autenticación para pruebas.
func newTestAuthUseCase(userRepo domain.UserRepository, jwtManager *jwt.Manager) *usecase.AuthUseCase {
	return usecase.NewAuthUseCase(userRepo, jwtManager)
}

// newTestProductUseCase crea un caso de uso de productos para pruebas.
func newTestProductUseCase(productRepo domain.ProductRepository, categoryRepo domain.CategoryRepository) *usecase.ProductUseCase {
	return usecase.NewProductUseCase(productRepo, categoryRepo)
}

// newTestCategoryUseCase crea un caso de uso de categorías para pruebas.
func newTestCategoryUseCase(categoryRepo domain.CategoryRepository) *usecase.CategoryUseCase {
	return usecase.NewCategoryUseCase(categoryRepo)
}

// newTestCartUseCase crea un caso de uso de carrito para pruebas.
func newTestCartUseCase(productRepo domain.ProductRepository) *usecase.CartUseCase {
	return usecase.NewCartUseCase(productRepo)
}

// newTestOrderUseCase crea un caso de uso de órdenes para pruebas.
func newTestOrderUseCase(orderRepo domain.OrderRepository, productRepo domain.ProductRepository) *usecase.OrderUseCase {
	return usecase.NewOrderUseCase(orderRepo, productRepo)
}

// newTestAuthHandler crea un handler de autenticación para pruebas.
func newTestAuthHandler(authUseCase *usecase.AuthUseCase) *handler.AuthHandler {
	return handler.NewAuthHandler(authUseCase)
}

// newTestGoogleAuthHandler crea un handler de Google OAuth para pruebas.
func newTestGoogleAuthHandler(authUseCase *usecase.AuthUseCase) *handler.GoogleAuthHandler {
	return handler.NewGoogleAuthHandler(config.GoogleOAuthConfig{
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		RedirectURL:  "http://localhost/auth/google/callback",
		UserInfoURL:  "http://localhost/userinfo",
	}, authUseCase, "test")
}

// newTestProductHandler crea un handler de productos para pruebas.
func newTestProductHandler(productUseCase *usecase.ProductUseCase) *handler.ProductHandler {
	return handler.NewProductHandler(productUseCase)
}

// newTestOrderHandler crea un handler de órdenes para pruebas.
func newTestOrderHandler(orderUseCase *usecase.OrderUseCase) *handler.OrderHandler {
	return handler.NewOrderHandler(orderUseCase)
}

// testAuthMiddleware crea un middleware de autenticación para pruebas.
func testAuthMiddleware(jwtManager *jwt.Manager) fiber.Handler {
	return func(c fiber.Ctx) error {
		token := c.Get("Authorization")
		if len(token) > 7 && token[:7] == "Bearer " {
			claims, err := jwtManager.Validate(token[7:])
			if err == nil {
				c.Locals("user_id", claims.UserID)
				c.Locals("email", claims.Email)
				c.Locals("role", claims.Role)
				return c.Next()
			}
		}
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}
}
