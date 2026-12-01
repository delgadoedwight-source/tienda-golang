package unit

import (
	"testing"

	"github.com/cleanarch/ecommerce-api/delivery/http/dto"
	"github.com/cleanarch/ecommerce-api/entity"
	"github.com/cleanarch/ecommerce-api/usecase"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
)

// mockProductRepo es un mock manual de domain.ProductRepository para pruebas.
type mockProductRepo struct {
	mock.Mock
}

func (m *mockProductRepo) Create(product *entity.Product) error {
	args := m.Called(product)
	return args.Error(0)
}

func (m *mockProductRepo) FindByID(id uint) (*entity.Product, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Product), args.Error(1)
}

func (m *mockProductRepo) FindAll(categoryID uint, page, limit int) ([]entity.Product, int64, error) {
	args := m.Called(categoryID, page, limit)
	return args.Get(0).([]entity.Product), args.Get(1).(int64), args.Error(2)
}

func (m *mockProductRepo) FindByName(name string, categoryID uint, page, limit int) ([]entity.Product, int64, error) {
	args := m.Called(name, categoryID, page, limit)
	return args.Get(0).([]entity.Product), args.Get(1).(int64), args.Error(2)
}

func (m *mockProductRepo) FindByCategorySlug(slug string, page, limit int) ([]entity.Product, int64, error) {
	args := m.Called(slug, page, limit)
	return args.Get(0).([]entity.Product), args.Get(1).(int64), args.Error(2)
}

func (m *mockProductRepo) Update(product *entity.Product) error {
	args := m.Called(product)
	return args.Error(0)
}

func (m *mockProductRepo) Delete(id uint) error {
	args := m.Called(id)
	return args.Error(0)
}

// mockCategoryRepo es un mock manual de domain.CategoryRepository.
type mockCategoryRepo struct {
	mock.Mock
}

func (m *mockCategoryRepo) Create(category *entity.Category) error {
	args := m.Called(category)
	return args.Error(0)
}

func (m *mockCategoryRepo) FindAll() ([]entity.Category, error) {
	args := m.Called()
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]entity.Category), args.Error(1)
}

func (m *mockCategoryRepo) FindByID(id uint) (*entity.Category, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Category), args.Error(1)
}

func (m *mockCategoryRepo) FindBySlug(slug string) (*entity.Category, error) {
	args := m.Called(slug)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Category), args.Error(1)
}

func (m *mockCategoryRepo) FindByName(name string) (*entity.Category, error) {
	args := m.Called(name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Category), args.Error(1)
}

func (m *mockCategoryRepo) FindOrCreateByName(name string) (*entity.Category, error) {
	args := m.Called(name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Category), args.Error(1)
}

func TestProductUseCase_Create_Success(t *testing.T) {
	repo := new(mockProductRepo)
	categories := new(mockCategoryRepo)
	uc := usecase.NewProductUseCase(repo, categories)

	category := &entity.Category{ID: 7, Name: "test", Slug: "test"}
	req := &dto.ProductRequest{
		Name:        "Test Product",
		Description: "A test product",
		Price:       29.99,
		Stock:       100,
		Category:    "test",
	}

	categories.On("FindOrCreateByName", "test").Return(category, nil)
	repo.On("Create", mock.MatchedBy(func(p *entity.Product) bool {
		return p.Name == req.Name && p.Price == req.Price && p.Stock == req.Stock && p.CategoryID == category.ID
	})).Return(nil)

	product, err := uc.Create(req)

	assert.NoError(t, err)
	assert.NotNil(t, product)
	assert.Equal(t, req.Name, product.Name)
	assert.Equal(t, req.Price, product.Price)
	assert.Equal(t, category.Name, product.Category)
	repo.AssertExpectations(t)
	categories.AssertExpectations(t)
}

func TestProductUseCase_GetByID_Success(t *testing.T) {
	repo := new(mockProductRepo)
	uc := usecase.NewProductUseCase(repo, new(mockCategoryRepo))

	expected := &entity.Product{ID: 1, Name: "Test Product", Price: 29.99}
	repo.On("FindByID", uint(1)).Return(expected, nil)

	product, err := uc.GetByID(1)

	assert.NoError(t, err)
	assert.Equal(t, expected.Name, product.Name)
	repo.AssertExpectations(t)
}

func TestProductUseCase_GetByID_NotFound(t *testing.T) {
	repo := new(mockProductRepo)
	uc := usecase.NewProductUseCase(repo, new(mockCategoryRepo))

	repo.On("FindByID", uint(999)).Return(nil, gorm.ErrRecordNotFound)

	product, err := uc.GetByID(999)

	assert.Error(t, err)
	assert.Nil(t, product)
	assert.Equal(t, "product not found", err.Error())
	repo.AssertExpectations(t)
}

func TestProductUseCase_List_Success(t *testing.T) {
	repo := new(mockProductRepo)
	uc := usecase.NewProductUseCase(repo, new(mockCategoryRepo))

	products := []entity.Product{
		{ID: 1, Name: "Product 1", CategoryID: 4, Category: "electronics"},
		{ID: 2, Name: "Product 2", CategoryID: 4, Category: "electronics"},
	}

	repo.On("FindAll", uint(4), 1, 10).Return(products, int64(2), nil)

	response, err := uc.List(4, 1, 10)

	assert.NoError(t, err)
	assert.Len(t, response.Data, 2)
	assert.Equal(t, int64(2), response.Total)
	assert.Equal(t, 1, response.Page)
	repo.AssertExpectations(t)
}

func TestProductUseCase_GetByName_Success(t *testing.T) {
	repo := new(mockProductRepo)
	uc := usecase.NewProductUseCase(repo, new(mockCategoryRepo))

	products := []entity.Product{
		{ID: 1, Name: "Teclado mecánico", CategoryID: 2, Category: "perifericos"},
		{ID: 2, Name: "Teclado inalámbrico", CategoryID: 2, Category: "perifericos"},
	}

	repo.On("FindByName", "teclado", uint(2), 1, 10).Return(products, int64(2), nil)

	response, err := uc.GetByName("teclado", 2, 1, 10)

	assert.NoError(t, err)
	assert.Len(t, response.Data, 2)
	assert.Equal(t, int64(2), response.Total)
	assert.Equal(t, 1, response.Page)
	assert.Equal(t, 10, response.Limit)
	repo.AssertExpectations(t)
}

func TestProductUseCase_GetByName_DefaultsPagination(t *testing.T) {
	repo := new(mockProductRepo)
	uc := usecase.NewProductUseCase(repo, new(mockCategoryRepo))

	repo.On("FindByName", "", uint(0), 1, 10).Return([]entity.Product{}, int64(0), nil)

	response, err := uc.GetByName("", 0, 0, 0)

	assert.NoError(t, err)
	assert.Equal(t, 1, response.Page)
	assert.Equal(t, 10, response.Limit)
	repo.AssertExpectations(t)
}

func TestProductUseCase_ListCategories_Success(t *testing.T) {
	repo := new(mockProductRepo)
	categories := new(mockCategoryRepo)
	uc := usecase.NewProductUseCase(repo, categories)

	expected := []entity.Category{
		{ID: 1, Name: "perifericos", Slug: "perifericos"},
		{ID: 2, Name: "pantallas", Slug: "pantallas"},
	}
	categories.On("FindAll").Return(expected, nil)

	result, err := uc.ListCategories()

	assert.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "perifericos", result[0].Name)
	categories.AssertExpectations(t)
}

func TestProductUseCase_Update_Success(t *testing.T) {
	repo := new(mockProductRepo)
	categories := new(mockCategoryRepo)
	uc := usecase.NewProductUseCase(repo, categories)

	category := &entity.Category{ID: 7, Name: "test", Slug: "test"}
	req := &dto.ProductRequest{
		Name:     "Updated Product",
		Price:    39.99,
		Stock:    50,
		Category: "test",
	}

	repo.On("FindByID", uint(1)).Return(&entity.Product{ID: 1, Name: "Old"}, nil)
	categories.On("FindOrCreateByName", "test").Return(category, nil)
	repo.On("Update", mock.MatchedBy(func(p *entity.Product) bool {
		return p.ID == 1 && p.Name == req.Name && p.Price == req.Price && p.CategoryID == category.ID
	})).Return(nil)

	product, err := uc.Update(1, req)

	assert.NoError(t, err)
	assert.Equal(t, req.Name, product.Name)
	repo.AssertExpectations(t)
	categories.AssertExpectations(t)
}

func TestProductUseCase_Delete_Success(t *testing.T) {
	repo := new(mockProductRepo)
	uc := usecase.NewProductUseCase(repo, new(mockCategoryRepo))

	repo.On("FindByID", uint(1)).Return(&entity.Product{ID: 1}, nil)
	repo.On("Delete", uint(1)).Return(nil)

	err := uc.Delete(1)

	assert.NoError(t, err)
	repo.AssertExpectations(t)
}
