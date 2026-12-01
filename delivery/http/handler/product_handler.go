package handler

import (
	"strconv"

	"github.com/cleanarch/ecommerce-api/delivery/http/dto"
	"github.com/cleanarch/ecommerce-api/usecase"
	"github.com/gofiber/fiber/v3"
)

// ProductHandler maneja las peticiones HTTP de productos.
type ProductHandler struct {
	productUseCase *usecase.ProductUseCase
}

// NewProductHandler crea una nueva instancia de ProductHandler.
func NewProductHandler(productUseCase *usecase.ProductUseCase) *ProductHandler {
	return &ProductHandler{productUseCase: productUseCase}
}

// swagger:route POST /api/v1/products products createProduct
//
// Crea un nuevo producto (solo admin).
//
//	Security:
//	  BearerAuth:
//
//	Responses:
//	  201: productResponse
//	  400: errorResponse
//	  401: errorResponse
//	  403: errorResponse
func (h *ProductHandler) Create(c fiber.Ctx) error {
	var req dto.ProductRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: "invalid request body"})
	}

	if req.Name == "" || (req.CategoryID == 0 && req.Category == "") || req.Price <= 0 || req.Stock < 0 {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "validation failed",
			Message: "name, category are required; price must be > 0; stock must be >= 0",
		})
	}

	product, err := h.productUseCase.Create(&req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{Error: err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(product)
}

// swagger:route GET /api/v1/products/{id} products getProduct
//
// Obtiene un producto por su ID.
//
//	Responses:
//	  200: productResponse
//	  404: errorResponse
func (h *ProductHandler) GetByID(c fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: "invalid product id"})
	}

	product, err := h.productUseCase.GetByID(uint(id))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(dto.ErrorResponse{Error: err.Error()})
	}

	return c.Status(fiber.StatusOK).JSON(product)
}

// swagger:route GET /api/v1/products products listProducts
//
// Lista productos con paginación y filtro por categoría.
//
//	Responses:
//	  200: productListResponse
func (h *ProductHandler) List(c fiber.Ctx) error {
	categoryID, _ := strconv.ParseUint(c.Query("category_id", "0"), 10, 32)
	category := c.Query("category")

	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	var (
		response *dto.ProductListResponse
		err      error
	)
	if categoryID > 0 {
		response, err = h.productUseCase.List(uint(categoryID), page, limit)
	} else if category != "" {
		// Compatibilidad con filtros antiguos por slug de categoría.
		response, err = h.productUseCase.ListByCategorySlug(category, page, limit)
	} else {
		response, err = h.productUseCase.List(0, page, limit)
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{Error: err.Error()})
	}

	return c.Status(fiber.StatusOK).JSON(response)
}

// swagger:route PUT /api/v1/products/{id} products updateProduct
//
// Actualiza un producto existente (solo admin).
//
//	Security:
//	  BearerAuth:
//
//	Responses:
//	  200: productResponse
//	  400: errorResponse
//	  404: errorResponse
func (h *ProductHandler) Update(c fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: "invalid product id"})
	}

	var req dto.ProductRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: "invalid request body"})
	}

	if req.Name == "" || (req.CategoryID == 0 && req.Category == "") || req.Price <= 0 || req.Stock < 0 {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "validation failed",
			Message: "name, category are required; price must be > 0; stock must be >= 0",
		})
	}

	product, err := h.productUseCase.Update(uint(id), &req)
	if err != nil {
		if err.Error() == "product not found" {
			return c.Status(fiber.StatusNotFound).JSON(dto.ErrorResponse{Error: err.Error()})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{Error: err.Error()})
	}

	return c.Status(fiber.StatusOK).JSON(product)
}

// swagger:route DELETE /api/v1/products/{id} products deleteProduct
//
// Elimina un producto por su ID (solo admin).
//
//	Security:
//	  BearerAuth:
//
//	Responses:
//	  204: noContent
//	  404: errorResponse
func (h *ProductHandler) Delete(c fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: "invalid product id"})
	}

	if err := h.productUseCase.Delete(uint(id)); err != nil {
		if err.Error() == "product not found" {
			return c.Status(fiber.StatusNotFound).JSON(dto.ErrorResponse{Error: err.Error()})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{Error: err.Error()})
	}

	return c.SendStatus(fiber.StatusNoContent)
}
