package domain

import "github.com/cleanarch/ecommerce-api/entity"

// ProductRepository define las operaciones de persistencia de productos.
type ProductRepository interface {
	Create(product *entity.Product) error
	FindByID(id uint) (*entity.Product, error)
	FindAll(category string, page, limit int) ([]entity.Product, int64, error)
	FindByName(name, category string, page, limit int) ([]entity.Product, int64, error)
	// FindCategories retorna las categorías distintas del catálogo para el menú de la tienda.
	FindCategories() ([]string, error)
	Update(product *entity.Product) error
	Delete(id uint) error
}
