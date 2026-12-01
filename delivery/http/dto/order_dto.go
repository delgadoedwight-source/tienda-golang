package dto

import "time"

// OrderItemRequest línea de producto al crear una orden.
// @Description Producto y cantidad a comprar
type OrderItemRequest struct {
	ProductID uint `json:"product_id" example:"1" validate:"required"`
	Quantity  int  `json:"quantity" example:"2" validate:"required,gt=0"`
}

// OrderRequest body para crear una orden.
// @Description Productos a comprar en la orden
type OrderRequest struct {
	Items []OrderItemRequest `json:"items" validate:"required,min=1,dive"`
}

// OrderStatusRequest body para actualizar el estado de una orden.
// @Description Nuevo estado de la orden
type OrderStatusRequest struct {
	Status string `json:"status" example:"paid" validate:"required,oneof=pending paid shipped delivered cancelled"`
}

// OrderResponse datos de una orden.
// @Description Información completa de una orden
type OrderResponse struct {
	ID        uint                `json:"id"`
	UserID    uint                `json:"user_id"`
	UserName  string              `json:"user_name"`
	UserEmail string              `json:"user_email"`
	Items     []OrderItemResponse `json:"items"`
	Total     float64             `json:"total"`
	Status    string              `json:"status"`
	CreatedAt time.Time           `json:"created_at"`
}

// CheckoutResponse resultado de finalizar la compra desde la tienda pública.
// @Description Orden creada a partir del carrito
type CheckoutResponse struct {
	OrderID uint    `json:"order_id"`
	Total   float64 `json:"total"`
	Status  string  `json:"status"`
}

// CartValidationRequest body para validar operaciones de carrito.
type CartValidationRequest struct {
	ProductID       uint `json:"product_id"`
	Quantity        int  `json:"quantity"`
	CurrentQuantity int  `json:"current_quantity"`
}

// CartValidationResponse confirma que la operación del carrito es válida.
type CartValidationResponse struct {
	OK             bool   `json:"ok"`
	ProductID      uint   `json:"product_id"`
	CartQuantity   int    `json:"cart_quantity"`
	AvailableStock int    `json:"available_stock"`
	Message        string `json:"message,omitempty"`
}

// OrderListResponse lista paginada de órdenes.
// @Description Órdenes registradas con filtro por estado
type OrderListResponse struct {
	Data  []OrderResponse `json:"data"`
	Total int64           `json:"total"`
	Page  int             `json:"page"`
	Limit int             `json:"limit"`
}

// OrderItemResponse línea de una orden con datos del producto.
// @Description Producto comprado dentro de la orden
type OrderItemResponse struct {
	ProductID uint    `json:"product_id"`
	Name      string  `json:"name"`
	Quantity  int     `json:"quantity"`
	UnitPrice float64 `json:"unit_price"`
}
