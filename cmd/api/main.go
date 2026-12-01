package main

import (
	"log"
	"net/http"

	"github.com/cleanarch/ecommerce-api/config"
	httpdelivery "github.com/cleanarch/ecommerce-api/delivery/http"
	"github.com/cleanarch/ecommerce-api/delivery/http/handler"
	"github.com/cleanarch/ecommerce-api/pkg/database"
	"github.com/cleanarch/ecommerce-api/pkg/jwt"
	"github.com/cleanarch/ecommerce-api/pkg/upload"
	"github.com/cleanarch/ecommerce-api/repository"
	"github.com/cleanarch/ecommerce-api/usecase"
	"github.com/cleanarch/ecommerce-api/web"
	"github.com/gofiber/template/html/v3"
)

// Package main E-Commerce API.
//
// API REST de e-commerce con Clean Architecture (Go + Fiber v3 + GORM).
//
//	Schemes: http, https
//	Host: localhost:3000
//	BasePath: /
//	Version: 1.0.0
//	License: MIT https://opensource.org/licenses/MIT
//	Contact: API Support <support@example.com>
//
//	Consumes:
//	- application/json
//
//	Produces:
//	- application/json
//
//	SecurityDefinitions:
//	BearerAuth:
//	  type: apiKey
//	  name: Authorization
//	  in: header
//	  description: Ingresa "Bearer <token>" obtenido en /auth/login
//
// swagger:meta
func main() {
	// 1. Cargar configuración desde variables de entorno / .env
	cfg := config.Load()

	// 2. Conectar a la base de datos y ejecutar migraciones
	db, err := database.Connect(database.Config{
		Host:     cfg.DB.Host,
		Port:     cfg.DB.Port,
		User:     cfg.DB.User,
		Password: cfg.DB.Password,
		DBName:   cfg.DB.DBName,
		SSLMode:  cfg.DB.SSLMode,
	})
	if err != nil {
		log.Fatalf("Could not connect to database: %v", err)
	}

	// 3. Inicializar capa de infraestructura (JWT)
	jwtManager := jwt.NewManager(cfg.JWTSecret, cfg.JWTExpirationHrs)

	// 4. Inicializar repositorios (capa de datos)
	userRepo := repository.NewUserRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	productRepo := repository.NewProductRepository(db)
	orderRepo := repository.NewOrderRepository(db)

	// 5. Inicializar casos de uso (capa de lógica de negocio)
	authUseCase := usecase.NewAuthUseCase(userRepo, jwtManager, cfg.AdminEmails...)
	categoryUseCase := usecase.NewCategoryUseCase(categoryRepo)
	productUseCase := usecase.NewProductUseCase(productRepo, categoryRepo)
	orderUseCase := usecase.NewOrderUseCase(orderRepo, productRepo)
	cartUseCase := usecase.NewCartUseCase(productRepo)

	// 6. Inicializar handlers HTTP (capa de entrega)
	authHandler := handler.NewAuthHandler(authUseCase)
	productHandler := handler.NewProductHandler(productUseCase)
	categoryHandler := handler.NewCategoryHandler(categoryUseCase)
	orderHandler := handler.NewOrderHandler(orderUseCase)
	googleHandler := handler.NewGoogleAuthHandler(cfg.Google, authUseCase, cfg.AppEnv)

	uploadConfig := upload.Config{
		UploadDir: "./uploads",
		BaseURL:   "",
	}
	uploadHandler := handler.NewUploadHandler(uploadConfig)

	// 7. Motor de plantillas HTML para la interfaz gráfica (Fiber + Datastar)
	views := html.NewFileSystem(http.FS(web.Views()), ".html")
	webHandler := handler.NewWebHandler(productUseCase, categoryUseCase, authUseCase, orderUseCase, uploadConfig, views)
	storeHandler := handler.NewStoreHandler(productUseCase, categoryUseCase, authUseCase, orderUseCase, cartUseCase, views)

	// 8. Configurar rutas y levantar el servidor
	router := httpdelivery.NewRouter(
		views,
		authHandler,
		productHandler,
		categoryHandler,
		orderHandler,
		uploadHandler,
		webHandler,
		storeHandler,
		googleHandler,
		jwtManager,
	)
	router.RegisterRoutes()

	log.Printf("Server starting on port %s", cfg.AppPort)
	if err := router.App().Listen(":" + cfg.AppPort); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
