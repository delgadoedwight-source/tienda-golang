package entity

import "time"

// User representa un usuario del sistema (cliente o administrador).
type User struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"not null" json:"name"`
	Email     string    `gorm:"uniqueIndex;not null" json:"email"`
	Password  string    `gorm:"not null" json:"-"` // nunca se expone en JSON
	Role      string    `gorm:"not null;default:'admin'" json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// UserRoles define los roles disponibles en el sistema.
const (
	RoleAdmin    = "admin"
	RoleCustomer = "customer"
)
