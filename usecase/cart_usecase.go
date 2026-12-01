package usecase

import (
	"errors"
	"fmt"

	"github.com/cleanarch/ecommerce-api/delivery/http/dto"
	"github.com/cleanarch/ecommerce-api/domain"
	"gorm.io/gorm"
)

// CartUseCase valida operaciones del carrito contra el stock real en BD.
type CartUseCase struct {
	productRepo domain.ProductRepository
}

// NewCartUseCase crea una nueva instancia de CartUseCase.
func NewCartUseCase(productRepo domain.ProductRepository) *CartUseCase {
	return &CartUseCase{productRepo: productRepo}
}

// ValidateAdd valida que agregar quantity a currentQuantity no supere el stock.
func (uc *CartUseCase) ValidateAdd(productID uint, quantity, currentQuantity int) (*dto.CartValidationResponse, error) {
	if productID == 0 {
		return nil, errors.New("product_id is required")
	}
	if quantity <= 0 {
		return nil, errors.New("quantity must be greater than 0")
	}
	if currentQuantity < 0 {
		return nil, errors.New("current_quantity cannot be negative")
	}

	product, err := uc.productRepo.FindByID(productID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("product not found")
		}
		return nil, err
	}

	newQty := currentQuantity + quantity
	if newQty > product.Stock {
		return nil, NewInsufficientStockError(product.Name, product.Stock, newQty)
	}

	return &dto.CartValidationResponse{
		OK:             true,
		ProductID:      product.ID,
		CartQuantity:   newQty,
		AvailableStock: product.Stock,
	}, nil
}

// ValidateSet valida que la cantidad absoluta no supere el stock.
func (uc *CartUseCase) ValidateSet(productID uint, quantity int) (*dto.CartValidationResponse, error) {
	if productID == 0 {
		return nil, errors.New("product_id is required")
	}
	if quantity < 0 {
		return nil, errors.New("quantity cannot be negative")
	}

	product, err := uc.productRepo.FindByID(productID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("product not found")
		}
		return nil, err
	}

	if quantity > product.Stock {
		return nil, NewInsufficientStockError(product.Name, product.Stock, quantity)
	}

	return &dto.CartValidationResponse{
		OK:             true,
		ProductID:      product.ID,
		CartQuantity:   quantity,
		AvailableStock: product.Stock,
	}, nil
}

// InsufficientStockError representa un conflicto de stock.
type InsufficientStockError struct {
	ProductName string
	Available   int
	Requested   int
}

func (e *InsufficientStockError) Error() string {
	return fmt.Sprintf("stock insuficiente para %s: disponible %d, solicitado %d", e.ProductName, e.Available, e.Requested)
}

// NewInsufficientStockError crea un error tipado de stock.
func NewInsufficientStockError(name string, available, requested int) *InsufficientStockError {
	return &InsufficientStockError{ProductName: name, Available: available, Requested: requested}
}
