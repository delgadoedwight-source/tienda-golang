package handler

import (
	"strconv"

	"github.com/cleanarch/ecommerce-api/delivery/http/dto"
	"github.com/cleanarch/ecommerce-api/pkg/jwt"
	"github.com/cleanarch/ecommerce-api/usecase"
	"github.com/gofiber/fiber/v3"
)

// OrderHandler maneja las peticiones HTTP de órdenes.
type OrderHandler struct {
	orderUseCase *usecase.OrderUseCase
}

// NewOrderHandler crea una nueva instancia de OrderHandler.
func NewOrderHandler(orderUseCase *usecase.OrderUseCase) *OrderHandler {
	return &OrderHandler{orderUseCase: orderUseCase}
}

// swagger:route POST /api/v1/orders orders createOrder
//
// Crea una nueva orden de compra para el usuario autenticado.
//
//	Security:
//	  BearerAuth:
//
//	Responses:
//	  201: orderResponse
//	  400: errorResponse
//	  401: errorResponse
func (h *OrderHandler) Create(c fiber.Ctx) error {
	var req dto.OrderRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: "invalid request body"})
	}

	if len(req.Items) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: "order must contain at least one item"})
	}
	for _, item := range req.Items {
		if item.ProductID == 0 || item.Quantity <= 0 {
			return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
				Error:   "validation failed",
				Message: "each item requires a valid product_id and quantity > 0",
			})
		}
	}

	// El ID del usuario se obtiene del token JWT inyectado por el middleware
	userID := c.Locals("user_id").(uint)

	order, err := h.orderUseCase.Create(userID, &req)
	if err != nil {
		if err.Error() == "product not found" {
			return c.Status(fiber.StatusNotFound).JSON(dto.ErrorResponse{Error: err.Error()})
		}
		if err.Error() == "insufficient stock" {
			return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: err.Error()})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{Error: err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(order)
}

// swagger:route GET /api/v1/orders/{id} orders getOrder
//
// Obtiene una orden por su ID (solo el dueño o admin).
//
//	Security:
//	  BearerAuth:
//
//	Responses:
//	  200: orderResponse
//	  403: errorResponse
//	  404: errorResponse
func (h *OrderHandler) GetByID(c fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: "invalid order id"})
	}

	userID := c.Locals("user_id").(uint)
	role := c.Locals("role").(string)

	order, err := h.orderUseCase.GetByID(uint(id))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(dto.ErrorResponse{Error: err.Error()})
	}

	// Autorización: solo el dueño de la orden o un admin pueden verla
	if order.UserID != userID && role != "admin" {
		return c.Status(fiber.StatusForbidden).JSON(dto.ErrorResponse{Error: "forbidden"})
	}

	return c.Status(fiber.StatusOK).JSON(order)
}

// swagger:route GET /api/v1/orders orders listOrders
//
// Lista todas las órdenes del usuario autenticado.
//
//	Security:
//	  BearerAuth:
//
//	Responses:
//	  200: orderListResponse
//	  401: errorResponse
func (h *OrderHandler) List(c fiber.Ctx) error {
	userID := c.Locals("user_id").(uint)

	orders, err := h.orderUseCase.ListByUser(userID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{Error: err.Error()})
	}

	return c.Status(fiber.StatusOK).JSON(orders)
}

// swagger:route PATCH /api/v1/orders/{id}/status orders updateOrderStatus
//
// Actualiza el estado de una orden (solo admin).
//
//	Security:
//	  BearerAuth:
//
//	Responses:
//	  200: orderResponse
//	  400: errorResponse
//	  404: errorResponse
func (h *OrderHandler) UpdateStatus(c fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: "invalid order id"})
	}

	var req dto.OrderStatusRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: "invalid request body"})
	}

	// Validar que el estado sea uno de los permitidos
	validStatuses := map[string]bool{
		"pending": true, "paid": true, "shipped": true, "delivered": true, "cancelled": true,
	}
	if !validStatuses[req.Status] {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{
			Error:   "invalid status",
			Message: "status must be one of: pending, paid, shipped, delivered, cancelled",
		})
	}

	order, err := h.orderUseCase.UpdateStatus(uint(id), req.Status)
	if err != nil {
		if err.Error() == "order not found" {
			return c.Status(fiber.StatusNotFound).JSON(dto.ErrorResponse{Error: err.Error()})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{Error: err.Error()})
	}

	return c.Status(fiber.StatusOK).JSON(order)
}

// GetUserIDFromContext extrae el ID del usuario desde el contexto de Fiber.
func GetUserIDFromContext(c fiber.Ctx) uint {
	claims, ok := c.Locals("jwt").(*jwt.Claims)
	if !ok {
		return 0
	}
	return claims.UserID
}
