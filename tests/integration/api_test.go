package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/cleanarch/ecommerce-api/delivery/http/dto"
	"github.com/cleanarch/ecommerce-api/entity"
	"github.com/glebarez/sqlite"
	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"gorm.io/gorm"
)

// IntegrationSuite ejecuta pruebas de integración contra la API con SQLite en memoria.
type IntegrationSuite struct {
	suite.Suite
	app *fiber.App
	db  *gorm.DB
}

// SetupSuite inicializa la base de datos en memoria y la aplicación Fiber.
func (s *IntegrationSuite) SetupSuite() {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		s.T().Fatalf("failed to open test database: %v", err)
	}

	err = db.AutoMigrate(&entity.User{}, &entity.Category{}, &entity.Product{}, &entity.Order{}, &entity.OrderItem{})
	if err != nil {
		s.T().Fatalf("failed to migrate test database: %v", err)
	}

	s.db = db
	s.app = setupTestApp(db)
}

// TearDownSuite limpia la base de datos al finalizar.
func (s *IntegrationSuite) TearDownSuite() {
	sqlDB, _ := s.db.DB()
	sqlDB.Close()
}

// setupTestApp construye la aplicación Fiber con las dependencias reales.
func setupTestApp(db *gorm.DB) *fiber.App {
	app := fiber.New()

	// Repositorios reales con SQLite
	userRepo := newTestUserRepo(db)
	categoryRepo := newTestCategoryRepo(db)
	productRepo := newTestProductRepo(db)
	orderRepo := newTestOrderRepo(db)

	// JWT manager de prueba
	jwtManager := newTestJWTManager()

	// Casos de uso reales
	authUseCase := newTestAuthUseCase(userRepo, jwtManager)
	productUseCase := newTestProductUseCase(productRepo, categoryRepo)
	orderUseCase := newTestOrderUseCase(orderRepo, productRepo)

	// Handlers reales
	authHandler := newTestAuthHandler(authUseCase)
	googleHandler := newTestGoogleAuthHandler(authUseCase)
	productHandler := newTestProductHandler(productUseCase)
	orderHandler := newTestOrderHandler(orderUseCase)

	// Alias de autenticación híbrida en la raíz
	app.Post("/auth/register", authHandler.Register)
	app.Post("/auth/login", authHandler.Login)
	app.Get("/auth/google/login", googleHandler.Login)
	app.Get("/auth/google/callback", googleHandler.Callback)

	// Rutas
	api := app.Group("/api/v1")
	api.Post("/auth/register", authHandler.Register)
	api.Post("/auth/login", authHandler.Login)
	api.Get("/products", productHandler.List)
	api.Get("/products/:id", productHandler.GetByID)

	// Rutas protegidas con middleware
	protected := api.Group("", testAuthMiddleware(jwtManager))
	protected.Post("/products", productHandler.Create)
	protected.Delete("/products/:id", productHandler.Delete)
	protected.Post("/orders", orderHandler.Create)
	protected.Get("/orders", orderHandler.List)
	protected.Get("/orders/:id", orderHandler.GetByID)

	return app
}

// doRequest ejecuta una petición HTTP contra la app de prueba.
// Usa una URL absoluta con host para satisfacer la validación de Host
// que exige fasthttp >= 1.74 en app.Test().
func (s *IntegrationSuite) doRequest(method, path string, body []byte, token string) *http.Response {
	s.T().Helper()
	req, err := http.NewRequest(method, "http://localhost"+path, bytes.NewReader(body))
	if err != nil {
		s.T().Fatalf("failed to create request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := s.app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		s.T().Fatalf("%s %s failed: %v", method, path, err)
	}
	return resp
}

// decodeJSON deserializa el cuerpo de la respuesta al tipo indicado.
func decodeJSON[T any](s *IntegrationSuite, resp *http.Response) T {
	s.T().Helper()
	var v T
	if err := json.NewDecoder(resp.Body).Decode(&v); err != nil {
		s.T().Fatalf("failed to decode response: %v", err)
	}
	return v
}

// TestRegisterAndLogin prueba el flujo completo de registro y login.
func (s *IntegrationSuite) TestRegisterAndLogin() {
	registerBody, _ := json.Marshal(dto.RegisterRequest{
		Name:     "Integration Test",
		Email:    "integration@test.com",
		Password: "password123",
	})

	resp := s.doRequest("POST", "/api/v1/auth/register", registerBody, "")
	assert.Equal(s.T(), fiber.StatusCreated, resp.StatusCode)

	user := decodeJSON[dto.UserResponse](s, resp)
	assert.Equal(s.T(), "integration@test.com", user.Email)

	loginBody, _ := json.Marshal(dto.LoginRequest{
		Email:    "integration@test.com",
		Password: "password123",
	})

	resp = s.doRequest("POST", "/api/v1/auth/login", loginBody, "")
	assert.Equal(s.T(), fiber.StatusOK, resp.StatusCode)

	loginResp := decodeJSON[dto.LoginResponse](s, resp)
	assert.NotEmpty(s.T(), loginResp.Token)
}

// TestRegister_DuplicateEmail prueba que no se pueda registrar un email duplicado.
func (s *IntegrationSuite) TestRegister_DuplicateEmail() {
	body, _ := json.Marshal(dto.RegisterRequest{
		Name:     "Duplicate User",
		Email:    "duplicate@test.com",
		Password: "password123",
	})

	resp := s.doRequest("POST", "/api/v1/auth/register", body, "")
	assert.Equal(s.T(), fiber.StatusCreated, resp.StatusCode)

	resp = s.doRequest("POST", "/api/v1/auth/register", body, "")
	assert.Equal(s.T(), fiber.StatusConflict, resp.StatusCode)
}

// TestLogin_InvalidCredentials prueba login con credenciales incorrectas.
func (s *IntegrationSuite) TestLogin_InvalidCredentials() {
	body, _ := json.Marshal(dto.LoginRequest{
		Email:    "nonexistent@test.com",
		Password: "wrongpassword",
	})

	resp := s.doRequest("POST", "/api/v1/auth/login", body, "")
	assert.Equal(s.T(), fiber.StatusUnauthorized, resp.StatusCode)
}

// TestProductCRUD prueba el flujo completo de creación y listado de productos.
func (s *IntegrationSuite) TestProductCRUD() {
	body, _ := json.Marshal(dto.ProductRequest{
		Name:        "Integration Product",
		Description: "Created in integration test",
		Price:       99.99,
		Stock:       50,
		Category:    "test",
	})

	token := s.getAuthToken()
	resp := s.doRequest("POST", "/api/v1/products", body, token)
	assert.Equal(s.T(), fiber.StatusCreated, resp.StatusCode)

	product := decodeJSON[dto.ProductResponse](s, resp)
	assert.Equal(s.T(), "Integration Product", product.Name)

	resp = s.doRequest("GET", "/api/v1/products?category=test", nil, "")
	assert.Equal(s.T(), fiber.StatusOK, resp.StatusCode)

	listResp := decodeJSON[dto.ProductListResponse](s, resp)
	assert.GreaterOrEqual(s.T(), listResp.Total, int64(1))
}

// TestCreateOrder prueba la creación de una orden con productos.
func (s *IntegrationSuite) TestCreateOrder() {
	body, _ := json.Marshal(dto.ProductRequest{
		Name:     "Order Product",
		Price:    25.0,
		Stock:    10,
		Category: "orders",
	})

	token := s.getAuthToken()
	resp := s.doRequest("POST", "/api/v1/products", body, token)
	assert.Equal(s.T(), fiber.StatusCreated, resp.StatusCode)

	product := decodeJSON[dto.ProductResponse](s, resp)

	orderBody, _ := json.Marshal(dto.OrderRequest{
		Items: []dto.OrderItemRequest{{ProductID: product.ID, Quantity: 3}},
	})

	resp = s.doRequest("POST", "/api/v1/orders", orderBody, token)
	assert.Equal(s.T(), fiber.StatusCreated, resp.StatusCode)

	order := decodeJSON[dto.OrderResponse](s, resp)
	assert.Equal(s.T(), float64(75), order.Total) // 3 * 25.0
	assert.Equal(s.T(), "pending", order.Status)
}

// TestDeleteProductReferencedByOrder es la prueba de regresión del bug de FK:
// eliminar un producto que ya aparece en una orden no debe violar la restricción
// de clave forzada (SQLSTATE 23503). Con soft delete el producto desaparece del
// catálogo pero el historial de la orden se conserva intacto.
func (s *IntegrationSuite) TestDeleteProductReferencedByOrder() {
	token := s.getAuthToken()

	// 1. Crear producto
	body, _ := json.Marshal(dto.ProductRequest{
		Name:     "Soft Delete Product",
		Price:    10.0,
		Stock:    5,
		Category: "deletions",
	})
	resp := s.doRequest("POST", "/api/v1/products", body, token)
	s.Require().Equal(fiber.StatusCreated, resp.StatusCode)
	product := decodeJSON[dto.ProductResponse](s, resp)

	// 2. Crear una orden que referencia el producto
	orderBody, _ := json.Marshal(dto.OrderRequest{
		Items: []dto.OrderItemRequest{{ProductID: product.ID, Quantity: 1}},
	})
	resp = s.doRequest("POST", "/api/v1/orders", orderBody, token)
	s.Require().Equal(fiber.StatusCreated, resp.StatusCode)
	order := decodeJSON[dto.OrderResponse](s, resp)

	// 3. Eliminar el producto referenciado: antes devolvía 500
	// (violación de FK), ahora debe devolver 204 vía soft delete.
	resp = s.doRequest("DELETE", fmt.Sprintf("/api/v1/products/%d", product.ID), nil, token)
	s.Require().Equal(fiber.StatusNoContent, resp.StatusCode)

	// 4. El producto desaparece del catálogo: 404
	resp = s.doRequest("GET", fmt.Sprintf("/api/v1/products/%d", product.ID), nil, "")
	s.Require().Equal(fiber.StatusNotFound, resp.StatusCode)

	// 5. La orden conserva el nombre del producto y el total
	resp = s.doRequest("GET", fmt.Sprintf("/api/v1/orders/%d", order.ID), nil, token)
	s.Require().Equal(fiber.StatusOK, resp.StatusCode)
	fetched := decodeJSON[dto.OrderResponse](s, resp)
	s.Require().Len(fetched.Items, 1)
	s.Require().Equal("Soft Delete Product", fetched.Items[0].Name)
	s.Require().Equal(float64(10), fetched.Total)

	// 6. Un segundo borrado del mismo producto es 404 (ya no existe en catálogo)
	resp = s.doRequest("DELETE", fmt.Sprintf("/api/v1/products/%d", product.ID), nil, token)
	s.Require().Equal(fiber.StatusNotFound, resp.StatusCode)
}

// TestUnauthorizedAccess prueba que las rutas protegidas rechacen requests sin token.
func (s *IntegrationSuite) TestUnauthorizedAccess() {
	resp := s.doRequest("POST", "/api/v1/orders", []byte(`{"items":[]}`), "")
	assert.Equal(s.T(), fiber.StatusUnauthorized, resp.StatusCode)
}

// getAuthToken registra un usuario temporal con email único y retorna su token JWT.
func (s *IntegrationSuite) getAuthToken() string {
	uniqueEmail := fmt.Sprintf("token-%d@test.com", time.Now().UnixNano())

	body, _ := json.Marshal(dto.RegisterRequest{
		Name:     "Token User",
		Email:    uniqueEmail,
		Password: "password123",
	})
	resp := s.doRequest("POST", "/api/v1/auth/register", body, "")
	s.Require().Equal(fiber.StatusCreated, resp.StatusCode)

	loginBody, _ := json.Marshal(dto.LoginRequest{Email: uniqueEmail, Password: "password123"})
	resp = s.doRequest("POST", "/api/v1/auth/login", loginBody, "")
	s.Require().Equal(fiber.StatusOK, resp.StatusCode)

	loginResp := decodeJSON[dto.LoginResponse](s, resp)
	return loginResp.Token
}

// TestAuthAliasRegisterAndLogin prueba los endpoints /auth de la raíz.
func (s *IntegrationSuite) TestAuthAliasRegisterAndLogin() {
	email := fmt.Sprintf("alias-%d@test.com", time.Now().UnixNano())

	body, _ := json.Marshal(dto.RegisterRequest{
		Name:     "Alias User",
		Email:    email,
		Password: "password123",
	})
	resp := s.doRequest("POST", "/auth/register", body, "")
	s.Require().Equal(fiber.StatusCreated, resp.StatusCode)

	user := decodeJSON[dto.UserResponse](s, resp)
	assert.Equal(s.T(), entity.RoleCustomer, user.Role)

	loginBody, _ := json.Marshal(dto.LoginRequest{Email: email, Password: "password123"})
	resp = s.doRequest("POST", "/auth/login", loginBody, "")
	assert.Equal(s.T(), fiber.StatusOK, resp.StatusCode)

	loginResp := decodeJSON[dto.LoginResponse](s, resp)
	assert.NotEmpty(s.T(), loginResp.Token)
}

// TestLogin_LockoutReturnsTooManyRequests verifica el bloqueo tras tres fallos.
func (s *IntegrationSuite) TestLogin_LockoutReturnsTooManyRequests() {
	email := fmt.Sprintf("lockout-%d@test.com", time.Now().UnixNano())

	body, _ := json.Marshal(dto.RegisterRequest{
		Name:     "Lockout User",
		Email:    email,
		Password: "password123",
	})
	resp := s.doRequest("POST", "/auth/register", body, "")
	s.Require().Equal(fiber.StatusCreated, resp.StatusCode)

	loginBody, _ := json.Marshal(dto.LoginRequest{Email: email, Password: "wrong-password"})
	for i := 0; i < 3; i++ {
		resp = s.doRequest("POST", "/auth/login", loginBody, "")
		assert.Equal(s.T(), fiber.StatusUnauthorized, resp.StatusCode)
	}

	resp = s.doRequest("POST", "/auth/login", loginBody, "")
	assert.Equal(s.T(), fiber.StatusTooManyRequests, resp.StatusCode)
	assert.NotEmpty(s.T(), resp.Header.Get("Retry-After"))

	payload := decodeJSON[map[string]any](s, resp)
	assert.Equal(s.T(), "account locked", payload["error"])
	assert.NotNil(s.T(), payload["retry_after"])
}

// TestGoogleLogin_RedirectsWithStateCookie comprueba el inicio del flujo OAuth.
func (s *IntegrationSuite) TestGoogleLogin_RedirectsWithStateCookie() {
	resp := s.doRequest("GET", "/auth/google/login", nil, "")
	assert.Equal(s.T(), fiber.StatusSeeOther, resp.StatusCode)
	assert.Contains(s.T(), resp.Header.Get("Location"), "accounts.google.com")

	var stateCookie *http.Cookie
	for _, cookie := range resp.Cookies() {
		if cookie.Name == "oauth_state" {
			stateCookie = cookie
			break
		}
	}

	if assert.NotNil(s.T(), stateCookie) {
		assert.True(s.T(), stateCookie.HttpOnly)
		assert.NotEmpty(s.T(), stateCookie.Value)
	}
}

// TestGoogleCallback_RejectsInvalidState valida la protección CSRF.
func (s *IntegrationSuite) TestGoogleCallback_RejectsInvalidState() {
	resp := s.doRequest("GET", "/auth/google/callback?state=invalid&code=test", nil, "")
	assert.Equal(s.T(), fiber.StatusBadRequest, resp.StatusCode)
}

// TestIntegrationSuite ejecuta la suite de pruebas de integración.
func TestIntegrationSuite(t *testing.T) {
	suite.Run(t, new(IntegrationSuite))
}
