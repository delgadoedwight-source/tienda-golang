package entity

import (
	"time"

	"gorm.io/gorm"
)

// Product representa un producto disponible en la tienda.
// Usa soft delete: los productos referenciados por órdenes
// se marcan como eliminados sin borrarlos físicamente, preservando
// la integridad referencial del historial de compras.
type Product struct {
	ID          uint    `gorm:"primaryKey" json:"id"`
	Name        string  `gorm:"not null" json:"name"`
	Description string  `gorm:"type:text" json:"description"`
	Price       float64 `gorm:"not null;check:price >= 0" json:"price"`
	Stock       int     `gorm:"not null;check:stock >= 0" json:"stock"`
	// CategoryID queda nullable a nivel de BD para permitir migrar catálogos
	// antiguos sin romper el arranque; la capa de aplicación siempre lo exige.
	CategoryID  uint     `gorm:"index" json:"category_id"`
	CategoryRef Category `gorm:"foreignKey:CategoryID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"category_ref,omitempty"`
	// Category mantiene compatibilidad con datos/respuestas antiguas.
	Category  string         `gorm:"index" json:"category"`
	ImageURL  string         `json:"image_url"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
