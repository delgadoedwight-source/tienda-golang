package usecase

import (
	"errors"

	"github.com/cleanarch/ecommerce-api/delivery/http/dto"
	"github.com/cleanarch/ecommerce-api/domain"
	"github.com/cleanarch/ecommerce-api/entity"
	"gorm.io/gorm"
)

// OrderUseCase contiene la lógica de negocio de órdenes de compra.
type OrderUseCase struct {
	orderRepo   domain.OrderRepository
	productRepo domain.ProductRepository
}

// NewOrderUseCase crea una nueva instancia de OrderUseCase.
func NewOrderUseCase(orderRepo domain.OrderRepository, productRepo domain.ProductRepository) *OrderUseCase {
	return &OrderUseCase{
		orderRepo:   orderRepo,
		productRepo: productRepo,
	}
}

// Create crea una nueva orden para el usuario, validando stock y calculando el total.
// La operación se ejecuta dentro de una transacción para garantizar consistencia.
func (uc *OrderUseCase) Create(userID uint, req *dto.OrderRequest) (*dto.OrderResponse, error) {
	consolidated := consolidateOrderItems(req.Items)
	if len(consolidated) == 0 {
		return nil, errors.New("order must contain at least one item")
	}

	items := make([]entity.OrderItem, 0, len(consolidated))
	var total float64

	for _, itemReq := range consolidated {
		if itemReq.ProductID == 0 || itemReq.Quantity <= 0 {
			return nil, errors.New("invalid order item")
		}

		product, err := uc.productRepo.FindByID(itemReq.ProductID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errors.New("product not found")
			}
			return nil, err
		}

		if product.Stock < itemReq.Quantity {
			return nil, NewInsufficientStockError(product.Name, product.Stock, itemReq.Quantity)
		}

		items = append(items, entity.OrderItem{
			ProductID: product.ID,
			Quantity:  itemReq.Quantity,
			UnitPrice: product.Price,
		})
		total += product.Price * float64(itemReq.Quantity)
	}

	order := &entity.Order{
		UserID: userID,
		Items:  items,
		Total:  total,
		Status: entity.OrderStatusPending,
	}

	// Persistir la orden y decrementar el stock de forma transaccional.
	// El UPDATE condicional evita sobreventa ante concurrencia.
	err := uc.orderRepo.WithTransaction(func(tx *gorm.DB) error {
		if err := tx.Create(order).Error; err != nil {
			return err
		}
		for _, item := range order.Items {
			result := tx.Model(&entity.Product{}).
				Where("id = ? AND stock >= ? AND deleted_at IS NULL", item.ProductID, item.Quantity).
				UpdateColumn("stock", gorm.Expr("stock - ?", item.Quantity))
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				var p entity.Product
				if err := tx.Select("id", "name", "stock").First(&p, item.ProductID).Error; err != nil {
					if errors.Is(err, gorm.ErrRecordNotFound) {
						return errors.New("product not found")
					}
					return err
				}
				return NewInsufficientStockError(p.Name, p.Stock, item.Quantity)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return toOrderResponse(order), nil
}

func consolidateOrderItems(items []dto.OrderItemRequest) []dto.OrderItemRequest {
	merged := make([]dto.OrderItemRequest, 0, len(items))
	index := map[uint]int{}
	for _, item := range items {
		if idx, ok := index[item.ProductID]; ok {
			merged[idx].Quantity += item.Quantity
			continue
		}
		index[item.ProductID] = len(merged)
		merged = append(merged, dto.OrderItemRequest{ProductID: item.ProductID, Quantity: item.Quantity})
	}
	return merged
}

// GetByID obtiene una orden por su ID.
func (uc *OrderUseCase) GetByID(id uint) (*dto.OrderResponse, error) {
	order, err := uc.orderRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("order not found")
		}
		return nil, err
	}
	return toOrderResponse(order), nil
}

// ListByUser retorna todas las órdenes de un usuario.
func (uc *OrderUseCase) ListByUser(userID uint) ([]dto.OrderResponse, error) {
	orders, err := uc.orderRepo.FindByUserID(userID)
	if err != nil {
		return nil, err
	}

	responses := make([]dto.OrderResponse, len(orders))
	for i := range orders {
		responses[i] = *toOrderResponse(&orders[i])
	}
	return responses, nil
}

// ListAll retorna órdenes paginadas filtrando opcionalmente por estado.
func (uc *OrderUseCase) ListAll(status string, page, limit int) (*dto.OrderListResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	orders, total, err := uc.orderRepo.FindAll(status, page, limit)
	if err != nil {
		return nil, err
	}

	data := make([]dto.OrderResponse, len(orders))
	for i := range orders {
		data[i] = *toOrderResponse(&orders[i])
	}

	return &dto.OrderListResponse{
		Data:  data,
		Total: total,
		Page:  page,
		Limit: limit,
	}, nil
}

// UpdateStatus actualiza el estado de una orden existente.
func (uc *OrderUseCase) UpdateStatus(id uint, status string) (*dto.OrderResponse, error) {
	if _, err := uc.orderRepo.FindByID(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("order not found")
		}
		return nil, err
	}

	if err := uc.orderRepo.UpdateStatus(id, entity.OrderStatus(status)); err != nil {
		return nil, err
	}

	order, err := uc.orderRepo.FindByID(id)
	if err != nil {
		return nil, err
	}
	return toOrderResponse(order), nil
}

// toOrderResponse convierte la entidad orden al DTO de respuesta.
func toOrderResponse(o *entity.Order) *dto.OrderResponse {
	items := make([]dto.OrderItemResponse, len(o.Items))
	for i, item := range o.Items {
		items[i] = dto.OrderItemResponse{
			ProductID: item.ProductID,
			Name:      item.Product.Name,
			Quantity:  item.Quantity,
			UnitPrice: item.UnitPrice,
		}
	}

	return &dto.OrderResponse{
		ID:        o.ID,
		UserID:    o.UserID,
		UserName:  o.User.Name,
		UserEmail: o.User.Email,
		Items:     items,
		Total:     o.Total,
		Status:    string(o.Status),
		CreatedAt: o.CreatedAt,
	}
}
