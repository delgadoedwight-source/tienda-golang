package repository

import (
	"strings"

	"github.com/cleanarch/ecommerce-api/domain"
	"github.com/cleanarch/ecommerce-api/entity"
	"gorm.io/gorm"
)

// productRepository implementa domain.ProductRepository con GORM.
type productRepository struct {
	db *gorm.DB
}

// NewProductRepository crea una nueva implementación de ProductRepository.
func NewProductRepository(db *gorm.DB) domain.ProductRepository {
	return &productRepository{db: db}
}

func (r *productRepository) Create(product *entity.Product) error {
	return r.db.Create(product).Error
}

func (r *productRepository) FindByID(id uint) (*entity.Product, error) {
	var product entity.Product
	if err := r.db.Preload("CategoryRef").First(&product, id).Error; err != nil {
		return nil, err
	}
	return &product, nil
}

func (r *productRepository) FindAll(categoryID uint, page, limit int) ([]entity.Product, int64, error) {
	var products []entity.Product
	var total int64

	query := r.db.Model(&entity.Product{}).Preload("CategoryRef")
	if categoryID > 0 {
		query = query.Where("category_id = ?", categoryID)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := pageOffset(page, limit)
	if err := query.Offset(offset).Limit(limit).Order("id DESC").Find(&products).Error; err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

// FindByName busca productos por coincidencia parcial de nombre y categoría.
// Usa LOWER(...) LIKE para que el filtro sea insensible a mayúsculas tanto en
// PostgreSQL como en SQLite (usado en pruebas).
func (r *productRepository) FindByName(name string, categoryID uint, page, limit int) ([]entity.Product, int64, error) {
	var products []entity.Product
	var total int64

	query := r.db.Model(&entity.Product{}).Preload("CategoryRef")
	if name != "" {
		query = query.Where("LOWER(name) LIKE ?", "%"+strings.ToLower(name)+"%")
	}
	if categoryID > 0 {
		query = query.Where("category_id = ?", categoryID)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := pageOffset(page, limit)
	if err := query.Offset(offset).Limit(limit).Order("id DESC").Find(&products).Error; err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

// FindByCategorySlug lista productos pertenecientes a una categoría por slug.
func (r *productRepository) FindByCategorySlug(slug string, page, limit int) ([]entity.Product, int64, error) {
	var products []entity.Product
	var total int64

	query := r.db.Model(&entity.Product{}).
		Joins("JOIN categories ON categories.id = products.category_id").
		Where("categories.slug = ?", strings.ToLower(strings.TrimSpace(slug))).
		Preload("CategoryRef")

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := pageOffset(page, limit)
	if err := query.Offset(offset).Limit(limit).Order("products.id DESC").Find(&products).Error; err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

func (r *productRepository) Update(product *entity.Product) error {
	return r.db.Save(product).Error
}

func (r *productRepository) Delete(id uint) error {
	return r.db.Delete(&entity.Product{}, id).Error
}

func pageOffset(page, limit int) int {
	offset := (page - 1) * limit
	if offset < 0 {
		return 0
	}
	return offset
}
