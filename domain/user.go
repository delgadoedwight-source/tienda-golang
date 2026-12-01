package domain

import "github.com/cleanarch/ecommerce-api/entity"

// UserWithOrderCount agrega el número de órdenes registradas a un usuario.
type UserWithOrderCount struct {
	User       entity.User
	OrderCount int64
}

// UserRepository define las operaciones de persistencia de usuarios.
// El dominio depende de esta abstracción, no de la implementación concreta.
type UserRepository interface {
	Create(user *entity.User) error
	Update(user *entity.User) error
	FindByEmail(email string) (*entity.User, error)
	FindByID(id uint) (*entity.User, error)
	// FindAllWithOrderCount lista usuarios paginados filtrando por nombre e
	// incluye la cantidad de órdenes asociadas a cada uno.
	FindAllWithOrderCount(name string, page, limit int) ([]UserWithOrderCount, int64, error)
}
