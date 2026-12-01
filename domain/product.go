package domain

import "github.com/cleanarch/ecommerce-api/entity"

// ProductRepository define las operaciones de persistencia de productos.
type ProductRepository interface {
	Create(product *entity.Product) error
	FindByID(id uint) (*entity.Product, error)
	FindAll(categoryID uint, page, limit int) ([]entity.Product, int64, error)
	FindByName(name string, categoryID uint, page, limit int) ([]entity.Product, int64, error)
	FindByCategorySlug(slug string, page, limit int) ([]entity.Product, int64, error)
	Update(product *entity.Product) error
	Delete(id uint) error
}
