package usecase

import (
	"errors"
	"strings"

	"github.com/cleanarch/ecommerce-api/delivery/http/dto"
	"github.com/cleanarch/ecommerce-api/domain"
	"github.com/cleanarch/ecommerce-api/entity"
	"gorm.io/gorm"
)

// ProductUseCase contiene la lógica de negocio de productos.
type ProductUseCase struct {
	productRepo  domain.ProductRepository
	categoryRepo domain.CategoryRepository
}

// NewProductUseCase crea una nueva instancia de ProductUseCase.
func NewProductUseCase(productRepo domain.ProductRepository, categoryRepo domain.CategoryRepository) *ProductUseCase {
	return &ProductUseCase{productRepo: productRepo, categoryRepo: categoryRepo}
}

// Create crea un nuevo producto.
func (uc *ProductUseCase) Create(req *dto.ProductRequest) (*dto.ProductResponse, error) {
	category, err := uc.resolveCategory(req)
	if err != nil {
		return nil, err
	}

	product := &entity.Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
		CategoryID:  category.ID,
		CategoryRef: *category,
		Category:    category.Name,
		ImageURL:    req.ImageURL,
	}

	if err := uc.productRepo.Create(product); err != nil {
		return nil, err
	}
	product.CategoryRef = *category
	return toProductResponse(product), nil
}

// GetByID obtiene un producto por su ID.
func (uc *ProductUseCase) GetByID(id uint) (*dto.ProductResponse, error) {
	product, err := uc.productRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("product not found")
		}
		return nil, err
	}
	return toProductResponse(product), nil
}

// List retorna productos paginados, opcionalmente filtrados por categoría.
func (uc *ProductUseCase) List(categoryID uint, page, limit int) (*dto.ProductListResponse, error) {
	page, limit = normalizePage(page, limit)
	products, total, err := uc.productRepo.FindAll(categoryID, page, limit)
	if err != nil {
		return nil, err
	}
	return toProductListResponse(products, total, page, limit), nil
}

// GetByName retorna productos paginados filtrando por nombre y categoría.
func (uc *ProductUseCase) GetByName(name string, categoryID uint, page, limit int) (*dto.ProductListResponse, error) {
	page, limit = normalizePage(page, limit)
	products, total, err := uc.productRepo.FindByName(name, categoryID, page, limit)
	if err != nil {
		return nil, err
	}
	return toProductListResponse(products, total, page, limit), nil
}

// ListByCategorySlug retorna productos paginados de una categoría.
func (uc *ProductUseCase) ListByCategorySlug(slug string, page, limit int) (*dto.ProductListResponse, error) {
	page, limit = normalizePage(page, limit)
	products, total, err := uc.productRepo.FindByCategorySlug(slug, page, limit)
	if err != nil {
		return nil, err
	}
	return toProductListResponse(products, total, page, limit), nil
}

// ListCategories retorna las categorías disponibles para el menú de la tienda.
func (uc *ProductUseCase) ListCategories() ([]dto.CategoryResponse, error) {
	categories, err := uc.categoryRepo.FindAll()
	if err != nil {
		return nil, err
	}
	resp := make([]dto.CategoryResponse, len(categories))
	for i := range categories {
		resp[i] = dto.CategoryResponse{ID: categories[i].ID, Name: categories[i].Name, Slug: categories[i].Slug}
	}
	return resp, nil
}

// Update actualiza un producto existente.
func (uc *ProductUseCase) Update(id uint, req *dto.ProductRequest) (*dto.ProductResponse, error) {
	product, err := uc.productRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("product not found")
		}
		return nil, err
	}

	category, err := uc.resolveCategory(req)
	if err != nil {
		return nil, err
	}

	product.Name = req.Name
	product.Description = req.Description
	product.Price = req.Price
	product.Stock = req.Stock
	product.CategoryID = category.ID
	product.CategoryRef = *category
	product.Category = category.Name
	product.ImageURL = req.ImageURL

	if err := uc.productRepo.Update(product); err != nil {
		return nil, err
	}

	return toProductResponse(product), nil
}

// Delete elimina un producto por su ID.
func (uc *ProductUseCase) Delete(id uint) error {
	if _, err := uc.productRepo.FindByID(id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("product not found")
		}
		return err
	}
	return uc.productRepo.Delete(id)
}

func (uc *ProductUseCase) resolveCategory(req *dto.ProductRequest) (*entity.Category, error) {
	if req.CategoryID > 0 {
		category, err := uc.categoryRepo.FindByID(req.CategoryID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errors.New("category not found")
			}
			return nil, err
		}
		return category, nil
	}

	name := strings.TrimSpace(req.Category)
	if name == "" {
		return nil, errors.New("category is required")
	}

	category, err := uc.categoryRepo.FindOrCreateByName(name)
	if err != nil {
		return nil, err
	}
	return category, nil
}

func normalizePage(page, limit int) (int, int) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	return page, limit
}

// toProductListResponse convierte una lista de entidades al DTO paginado.
func toProductListResponse(products []entity.Product, total int64, page, limit int) *dto.ProductListResponse {
	data := make([]dto.ProductResponse, len(products))
	for i := range products {
		data[i] = *toProductResponse(&products[i])
	}

	return &dto.ProductListResponse{
		Data:  data,
		Total: total,
		Page:  page,
		Limit: limit,
	}
}

// toProductResponse convierte la entidad producto al DTO de respuesta.
func toProductResponse(p *entity.Product) *dto.ProductResponse {
	categoryName := p.Category
	categorySlug := ""
	categoryID := p.CategoryID
	if p.CategoryRef.ID != 0 {
		categoryName = p.CategoryRef.Name
		categorySlug = p.CategoryRef.Slug
		categoryID = p.CategoryRef.ID
	}
	return &dto.ProductResponse{
		ID:           p.ID,
		Name:         p.Name,
		Description:  p.Description,
		Price:        p.Price,
		Stock:        p.Stock,
		CategoryID:   categoryID,
		Category:     categoryName,
		CategorySlug: categorySlug,
		ImageURL:     p.ImageURL,
	}
}
