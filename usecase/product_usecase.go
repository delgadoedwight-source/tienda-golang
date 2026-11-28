package usecase

import (
	"errors"

	"github.com/cleanarch/ecommerce-api/delivery/http/dto"
	"github.com/cleanarch/ecommerce-api/domain"
	"github.com/cleanarch/ecommerce-api/entity"
	"gorm.io/gorm"
)

// ProductUseCase contiene la lógica de negocio de productos.
type ProductUseCase struct {
	productRepo domain.ProductRepository
}

// NewProductUseCase crea una nueva instancia de ProductUseCase.
func NewProductUseCase(productRepo domain.ProductRepository) *ProductUseCase {
	return &ProductUseCase{productRepo: productRepo}
}

// Create crea un nuevo producto.
func (uc *ProductUseCase) Create(req *dto.ProductRequest) (*dto.ProductResponse, error) {
	product := &entity.Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
		Category:    req.Category,
		ImageURL:    req.ImageURL,
	}

	if err := uc.productRepo.Create(product); err != nil {
		return nil, err
	}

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
func (uc *ProductUseCase) List(category string, page, limit int) (*dto.ProductListResponse, error) {
	// Valores por defecto de paginación
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	products, total, err := uc.productRepo.FindAll(category, page, limit)
	if err != nil {
		return nil, err
	}

	return toProductListResponse(products, total, page, limit), nil
}

// GetByName retorna productos paginados filtrando por nombre y categoría.
// Ambos filtros son opcionales y se aplican con coincidencia parcial.
func (uc *ProductUseCase) GetByName(name, category string, page, limit int) (*dto.ProductListResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	products, total, err := uc.productRepo.FindByName(name, category, page, limit)
	if err != nil {
		return nil, err
	}

	return toProductListResponse(products, total, page, limit), nil
}

// ListCategories retorna las categorías disponibles para el menú de la tienda.
func (uc *ProductUseCase) ListCategories() ([]string, error) {
	return uc.productRepo.FindCategories()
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

	product.Name = req.Name
	product.Description = req.Description
	product.Price = req.Price
	product.Stock = req.Stock
	product.Category = req.Category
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
	return &dto.ProductResponse{
		ID:          p.ID,
		Name:        p.Name,
		Description: p.Description,
		Price:       p.Price,
		Stock:       p.Stock,
		Category:    p.Category,
		ImageURL:    p.ImageURL,
	}
}
