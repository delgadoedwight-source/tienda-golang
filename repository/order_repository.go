package repository

import (
	"github.com/cleanarch/ecommerce-api/domain"
	"github.com/cleanarch/ecommerce-api/entity"
	"gorm.io/gorm"
)

// orderRepository implementa domain.OrderRepository con GORM.
type orderRepository struct {
	db *gorm.DB
}

// NewOrderRepository crea una nueva implementación de OrderRepository.
func NewOrderRepository(db *gorm.DB) domain.OrderRepository {
	return &orderRepository{db: db}
}

func (r *orderRepository) Create(order *entity.Order) error {
	return r.db.Create(order).Error
}

// preloadProductUnscoped incluye productos con soft delete en las precargas,
// para que el historial de órdenes conserve nombre y datos del producto.
func preloadProductUnscoped(db *gorm.DB) *gorm.DB {
	return db.Unscoped()
}

func (r *orderRepository) FindByID(id uint) (*entity.Order, error) {
	var order entity.Order
	if err := r.db.
		Preload("Items.Product", preloadProductUnscoped).
		Preload("User").
		First(&order, id).Error; err != nil {
		return nil, err
	}
	return &order, nil
}

func (r *orderRepository) FindByUserID(userID uint) ([]entity.Order, error) {
	var orders []entity.Order
	if err := r.db.
		Preload("Items.Product", preloadProductUnscoped).
		Where("user_id = ?", userID).
		Order("id DESC").
		Find(&orders).Error; err != nil {
		return nil, err
	}
	return orders, nil
}

// FindAll lista órdenes paginadas filtrando opcionalmente por estado.
func (r *orderRepository) FindAll(status string, page, limit int) ([]entity.Order, int64, error) {
	var orders []entity.Order
	var total int64

	query := r.db.Model(&entity.Order{})
	if status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	if offset < 0 {
		offset = 0
	}

	if err := query.
		Preload("Items.Product", preloadProductUnscoped).
		Preload("User").
		Offset(offset).Limit(limit).Order("id DESC").
		Find(&orders).Error; err != nil {
		return nil, 0, err
	}

	return orders, total, nil
}

func (r *orderRepository) UpdateStatus(id uint, status entity.OrderStatus) error {
	return r.db.Model(&entity.Order{}).Where("id = ?", id).Update("status", status).Error
}

// WithTransaction ejecuta la función dada dentro de una transacción.
func (r *orderRepository) WithTransaction(fn func(tx *gorm.DB) error) error {
	return r.db.Transaction(fn)
}
