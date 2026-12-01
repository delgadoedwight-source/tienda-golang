package domain

import "github.com/cleanarch/ecommerce-api/entity"

// CategoryRepository define las operaciones de persistencia de categorías.
type CategoryRepository interface {
	Create(category *entity.Category) error
	FindAll() ([]entity.Category, error)
	FindByID(id uint) (*entity.Category, error)
	FindBySlug(slug string) (*entity.Category, error)
	FindByName(name string) (*entity.Category, error)
	FindOrCreateByName(name string) (*entity.Category, error)
}
