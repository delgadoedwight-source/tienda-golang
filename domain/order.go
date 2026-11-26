package domain

import (
	"github.com/cleanarch/ecommerce-api/entity"
	"gorm.io/gorm"
)

// OrderRepository define las operaciones de persistencia de órdenes.
type OrderRepository interface {
	Create(order *entity.Order) error
	FindByID(id uint) (*entity.Order, error)
	FindByUserID(userID uint) ([]entity.Order, error)
	// FindAll lista órdenes paginadas filtrando opcionalmente por estado.
	FindAll(status string, page, limit int) ([]entity.Order, int64, error)
	UpdateStatus(id uint, status entity.OrderStatus) error
	// WithTransaction ejecuta fn dentro de una transacción de base de datos.
	WithTransaction(fn func(tx *gorm.DB) error) error
}
