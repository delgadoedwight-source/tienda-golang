package dto

// ProductRequest body para crear/actualizar un producto.
// @Description Datos de un producto
type ProductRequest struct {
	Name        string  `json:"name" validate:"required,min=2,max=200"`
	Description string  `json:"description" validate:"max=2000"`
	Price       float64 `json:"price" validate:"required,gt=0"`
	Stock       int     `json:"stock" validate:"required,gte=0"`
	CategoryID  uint    `json:"category_id"`
	Category    string  `json:"category"`
	ImageURL    string  `json:"image_url"`
}

// CategoryResponse datos de una categoría.
// @Description Categoría del catálogo
type CategoryResponse struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

// ProductResponse datos de un producto.
// @Description Información completa de un producto
type ProductResponse struct {
	ID           uint    `json:"id"`
	Name         string  `json:"name"`
	Description  string  `json:"description"`
	Price        float64 `json:"price"`
	Stock        int     `json:"stock"`
	CategoryID   uint    `json:"category_id"`
	Category     string  `json:"category"`
	CategorySlug string  `json:"category_slug"`
	ImageURL     string  `json:"image_url"`
}

// ImageUploadResponse respuesta tras subir una imagen.
// @Description URL de la imagen subida
type ImageUploadResponse struct {
	ImageURL string `json:"image_url"`
}

// ProductListResponse respuesta paginada de productos.
// @Description Listado de productos con metadatos de paginación
type ProductListResponse struct {
	Data  []ProductResponse `json:"data"`
	Total int64             `json:"total"`
	Page  int               `json:"page"`
	Limit int               `json:"limit"`
}
