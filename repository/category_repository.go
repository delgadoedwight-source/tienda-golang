package repository

import (
	"errors"
	"strings"

	"github.com/cleanarch/ecommerce-api/domain"
	"github.com/cleanarch/ecommerce-api/entity"
	"gorm.io/gorm"
)

type categoryRepository struct {
	db *gorm.DB
}

// NewCategoryRepository crea una nueva implementación de CategoryRepository.
func NewCategoryRepository(db *gorm.DB) domain.CategoryRepository {
	return &categoryRepository{db: db}
}

func (r *categoryRepository) Create(category *entity.Category) error {
	category.Name = strings.TrimSpace(category.Name)
	category.Slug = entity.Slugify(category.Name)
	return r.db.Create(category).Error
}

func (r *categoryRepository) FindAll() ([]entity.Category, error) {
	var categories []entity.Category
	if err := r.db.Order("name ASC").Find(&categories).Error; err != nil {
		return nil, err
	}
	return categories, nil
}

func (r *categoryRepository) FindByID(id uint) (*entity.Category, error) {
	var category entity.Category
	if err := r.db.First(&category, id).Error; err != nil {
		return nil, err
	}
	return &category, nil
}

func (r *categoryRepository) FindBySlug(slug string) (*entity.Category, error) {
	var category entity.Category
	if err := r.db.Where("slug = ?", strings.ToLower(strings.TrimSpace(slug))).First(&category).Error; err != nil {
		return nil, err
	}
	return &category, nil
}

func (r *categoryRepository) FindByName(name string) (*entity.Category, error) {
	var category entity.Category
	if err := r.db.Where("LOWER(name) = ?", strings.ToLower(strings.TrimSpace(name))).First(&category).Error; err != nil {
		return nil, err
	}
	return &category, nil
}

func (r *categoryRepository) FindOrCreateByName(name string) (*entity.Category, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("category name is required")
	}

	if existing, err := r.FindByName(name); err == nil {
		return existing, nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	category := &entity.Category{Name: name, Slug: entity.Slugify(name)}
	if err := r.db.Create(category).Error; err != nil {
		// Carrera concurrente: reintentar lectura.
		if existing, findErr := r.FindByName(name); findErr == nil {
			return existing, nil
		}
		return nil, err
	}
	return category, nil
}
