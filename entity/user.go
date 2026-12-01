package entity

import "time"

// User representa un usuario del sistema (cliente o administrador).
type User struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"not null" json:"name"`
	Email     string    `gorm:"uniqueIndex;not null" json:"email"`
	Password  string    `gorm:"not null" json:"-"` // nunca se expone en JSON
	Role      string    `gorm:"not null;default:'customer'" json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Campos de control de intentos fallidos. No se exponen nunca en JSON.
	FailedLoginAttempts int        `gorm:"not null;default:0" json:"-"`
	LockedUntil         *time.Time `json:"-"`
}

// UserRoles define los roles disponibles en el sistema.
const (
	RoleAdmin    = "admin"
	RoleCustomer = "customer"
)
