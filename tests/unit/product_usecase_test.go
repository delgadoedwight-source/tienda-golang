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

func (m *mockProductRepo) FindAll(category string, page, limit int) ([]entity.Product, int64, error) {
	args := m.Called(category, page, limit)
	return args.Get(0).([]entity.Product), args.Get(1).(int64), args.Error(2)
}

func (m *mockProductRepo) FindByName(name, category string, page, limit int) ([]entity.Product, int64, error) {
	args := m.Called(name, category, page, limit)
	return args.Get(0).([]entity.Product), args.Get(1).(int64), args.Error(2)
}

func (m *mockProductRepo) FindCategories() ([]string, error) {
	args := m.Called()
	return args.Get(0).([]string), args.Error(1)
}

func (m *mockProductRepo) Update(product *entity.Product) error {
	args := m.Called(product)
	return args.Error(0)
}

func (m *mockProductRepo) Delete(id uint) error {
	args := m.Called(id)
	return args.Error(0)
}

func TestProductUseCase_Create_Success(t *testing.T) {
	repo := new(mockProductRepo)
	uc := usecase.NewProductUseCase(repo)

	req := &dto.ProductRequest{
		Name:        "Test Product",
		Description: "A test product",
		Price:       29.99,
		Stock:       100,
		Category:    "test",
	}

	repo.On("Create", mock.MatchedBy(func(p *entity.Product) bool {
		return p.Name == req.Name && p.Price == req.Price && p.Stock == req.Stock && p.Category == req.Category
	})).Return(nil)

	product, err := uc.Create(req)

	assert.NoError(t, err)
	assert.NotNil(t, product)
	assert.Equal(t, req.Name, product.Name)
	assert.Equal(t, req.Price, product.Price)
	repo.AssertExpectations(t)
}

func TestProductUseCase_GetByID_Success(t *testing.T) {
	repo := new(mockProductRepo)
	uc := usecase.NewProductUseCase(repo)

	expected := &entity.Product{ID: 1, Name: "Test Product", Price: 29.99}
	repo.On("FindByID", uint(1)).Return(expected, nil)

	product, err := uc.GetByID(1)

	assert.NoError(t, err)
	assert.Equal(t, expected.Name, product.Name)
	repo.AssertExpectations(t)
}

func TestProductUseCase_GetByID_NotFound(t *testing.T) {
	repo := new(mockProductRepo)
	uc := usecase.NewProductUseCase(repo)

	repo.On("FindByID", uint(999)).Return(nil, gorm.ErrRecordNotFound)

	product, err := uc.GetByID(999)

	assert.Error(t, err)
	assert.Nil(t, product)
	assert.Equal(t, "product not found", err.Error())
	repo.AssertExpectations(t)
}

func TestProductUseCase_List_Success(t *testing.T) {
	repo := new(mockProductRepo)
	uc := usecase.NewProductUseCase(repo)

	products := []entity.Product{
		{ID: 1, Name: "Product 1", Category: "electronics"},
		{ID: 2, Name: "Product 2", Category: "electronics"},
	}

	repo.On("FindAll", "electronics", 1, 10).Return(products, int64(2), nil)

	response, err := uc.List("electronics", 1, 10)

	assert.NoError(t, err)
	assert.Len(t, response.Data, 2)
	assert.Equal(t, int64(2), response.Total)
	assert.Equal(t, 1, response.Page)
	repo.AssertExpectations(t)
}

func TestProductUseCase_GetByName_Success(t *testing.T) {
	repo := new(mockProductRepo)
	uc := usecase.NewProductUseCase(repo)

	products := []entity.Product{
		{ID: 1, Name: "Teclado mecánico", Category: "perifericos"},
		{ID: 2, Name: "Teclado inalámbrico", Category: "perifericos"},
	}

	repo.On("FindByName", "teclado", "perifericos", 1, 10).Return(products, int64(2), nil)

	response, err := uc.GetByName("teclado", "perifericos", 1, 10)

	assert.NoError(t, err)
	assert.Len(t, response.Data, 2)
	assert.Equal(t, int64(2), response.Total)
	assert.Equal(t, 1, response.Page)
	assert.Equal(t, 10, response.Limit)
	repo.AssertExpectations(t)
}

func TestProductUseCase_GetByName_DefaultsPagination(t *testing.T) {
	repo := new(mockProductRepo)
	uc := usecase.NewProductUseCase(repo)

	repo.On("FindByName", "", "", 1, 10).Return([]entity.Product{}, int64(0), nil)

	response, err := uc.GetByName("", "", 0, 0)

	assert.NoError(t, err)
	assert.Equal(t, 1, response.Page)
	assert.Equal(t, 10, response.Limit)
	repo.AssertExpectations(t)
}

func TestProductUseCase_ListCategories_Success(t *testing.T) {
	repo := new(mockProductRepo)
	uc := usecase.NewProductUseCase(repo)

	expected := []string{"perifericos", "pantallas"}
	repo.On("FindCategories").Return(expected, nil)

	categories, err := uc.ListCategories()

	assert.NoError(t, err)
	assert.Equal(t, expected, categories)
	repo.AssertExpectations(t)
}

func TestProductUseCase_Update_Success(t *testing.T) {
	repo := new(mockProductRepo)
	uc := usecase.NewProductUseCase(repo)

	req := &dto.ProductRequest{
		Name:     "Updated Product",
		Price:    39.99,
		Stock:    50,
		Category: "test",
	}

	repo.On("FindByID", uint(1)).Return(&entity.Product{ID: 1, Name: "Old"}, nil)
	repo.On("Update", mock.MatchedBy(func(p *entity.Product) bool {
		return p.ID == 1 && p.Name == req.Name && p.Price == req.Price
	})).Return(nil)

	product, err := uc.Update(1, req)

	assert.NoError(t, err)
	assert.Equal(t, req.Name, product.Name)
	repo.AssertExpectations(t)
}

func TestProductUseCase_Delete_Success(t *testing.T) {
	repo := new(mockProductRepo)
	uc := usecase.NewProductUseCase(repo)

	repo.On("FindByID", uint(1)).Return(&entity.Product{ID: 1}, nil)
	repo.On("Delete", uint(1)).Return(nil)

	err := uc.Delete(1)

	assert.NoError(t, err)
	repo.AssertExpectations(t)
}
