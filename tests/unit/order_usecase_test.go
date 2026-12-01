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

// mockOrderRepo es un mock manual de domain.OrderRepository para pruebas.
type mockOrderRepo struct {
	mock.Mock
}

func (m *mockOrderRepo) Create(order *entity.Order) error {
	args := m.Called(order)
	return args.Error(0)
}

func (m *mockOrderRepo) FindByID(id uint) (*entity.Order, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Order), args.Error(1)
}

func (m *mockOrderRepo) FindByUserID(userID uint) ([]entity.Order, error) {
	args := m.Called(userID)
	return args.Get(0).([]entity.Order), args.Error(1)
}

func (m *mockOrderRepo) FindAll(status string, page, limit int) ([]entity.Order, int64, error) {
	args := m.Called(status, page, limit)
	return args.Get(0).([]entity.Order), args.Get(1).(int64), args.Error(2)
}

func (m *mockOrderRepo) UpdateStatus(id uint, status entity.OrderStatus) error {
	args := m.Called(id, status)
	return args.Error(0)
}

func (m *mockOrderRepo) WithTransaction(fn func(tx *gorm.DB) error) error {
	args := m.Called(fn)
	return args.Error(0)
}

func TestOrderUseCase_Create_Success(t *testing.T) {
	orderRepo := new(mockOrderRepo)
	productRepo := new(mockProductRepo)
	uc := usecase.NewOrderUseCase(orderRepo, productRepo)

	req := &dto.OrderRequest{
		Items: []dto.OrderItemRequest{
			{ProductID: 1, Quantity: 2},
		},
	}

	product := &entity.Product{ID: 1, Name: "Test Product", Price: 50.0, Stock: 10}

	productRepo.On("FindByID", uint(1)).Return(product, nil)
	orderRepo.On("WithTransaction", mock.AnythingOfType("func(*gorm.DB) error")).Return(nil)

	order, err := uc.Create(1, req)

	assert.NoError(t, err)
	assert.NotNil(t, order)
	assert.Equal(t, uint(1), order.UserID)
	assert.Len(t, order.Items, 1)
	assert.Equal(t, 100.0, order.Total) // 2 * 50.0
	assert.Equal(t, "pending", order.Status)
	orderRepo.AssertExpectations(t)
	productRepo.AssertExpectations(t)
}

func TestOrderUseCase_Create_InsufficientStock(t *testing.T) {
	orderRepo := new(mockOrderRepo)
	productRepo := new(mockProductRepo)
	uc := usecase.NewOrderUseCase(orderRepo, productRepo)

	req := &dto.OrderRequest{
		Items: []dto.OrderItemRequest{
			{ProductID: 1, Quantity: 100},
		},
	}

	product := &entity.Product{ID: 1, Name: "Test Product", Price: 50.0, Stock: 5}

	productRepo.On("FindByID", uint(1)).Return(product, nil)

	order, err := uc.Create(1, req)

	assert.Error(t, err)
	assert.Nil(t, order)
	assert.Contains(t, err.Error(), "stock insuficiente")
	productRepo.AssertExpectations(t)
}

func TestOrderUseCase_GetByID_Success(t *testing.T) {
	orderRepo := new(mockOrderRepo)
	productRepo := new(mockProductRepo)
	uc := usecase.NewOrderUseCase(orderRepo, productRepo)

	expected := &entity.Order{
		ID:     1,
		UserID: 1,
		Items: []entity.OrderItem{
			{ProductID: 1, Quantity: 2, UnitPrice: 50.0, Product: entity.Product{Name: "Test"}},
		},
		Total: 100.0,
	}

	orderRepo.On("FindByID", uint(1)).Return(expected, nil)

	order, err := uc.GetByID(1)

	assert.NoError(t, err)
	assert.Equal(t, float64(100), order.Total)
	assert.Len(t, order.Items, 1)
	orderRepo.AssertExpectations(t)
}

func TestOrderUseCase_GetByID_NotFound(t *testing.T) {
	orderRepo := new(mockOrderRepo)
	productRepo := new(mockProductRepo)
	uc := usecase.NewOrderUseCase(orderRepo, productRepo)

	orderRepo.On("FindByID", uint(999)).Return(nil, gorm.ErrRecordNotFound)

	order, err := uc.GetByID(999)

	assert.Error(t, err)
	assert.Nil(t, order)
	assert.Equal(t, "order not found", err.Error())
	orderRepo.AssertExpectations(t)
}

func TestOrderUseCase_ListByUser_Success(t *testing.T) {
	orderRepo := new(mockOrderRepo)
	productRepo := new(mockProductRepo)
	uc := usecase.NewOrderUseCase(orderRepo, productRepo)

	orders := []entity.Order{
		{ID: 1, UserID: 1, Total: 100.0},
		{ID: 2, UserID: 1, Total: 200.0},
	}

	orderRepo.On("FindByUserID", uint(1)).Return(orders, nil)

	result, err := uc.ListByUser(1)

	assert.NoError(t, err)
	assert.Len(t, result, 2)
	orderRepo.AssertExpectations(t)
}

func TestOrderUseCase_UpdateStatus_Success(t *testing.T) {
	orderRepo := new(mockOrderRepo)
	productRepo := new(mockProductRepo)
	uc := usecase.NewOrderUseCase(orderRepo, productRepo)

	updatedOrder := &entity.Order{ID: 1, Status: entity.OrderStatusPaid}

	orderRepo.On("FindByID", uint(1)).Return(&entity.Order{ID: 1}, nil).Once()
	orderRepo.On("UpdateStatus", uint(1), entity.OrderStatusPaid).Return(nil)
	orderRepo.On("FindByID", uint(1)).Return(updatedOrder, nil).Once()

	order, err := uc.UpdateStatus(1, "paid")

	assert.NoError(t, err)
	assert.Equal(t, "paid", order.Status)
	orderRepo.AssertExpectations(t)
}

func TestOrderUseCase_ListAll_Success(t *testing.T) {
	orderRepo := new(mockOrderRepo)
	productRepo := new(mockProductRepo)
	uc := usecase.NewOrderUseCase(orderRepo, productRepo)

	orders := []entity.Order{
		{
			ID:     1,
			UserID: 2,
			User:   entity.User{Name: "Ana Torres", Email: "ana@example.com"},
			Total:  120.50,
			Status: entity.OrderStatusPaid,
		},
	}

	orderRepo.On("FindAll", "paid", 1, 10).Return(orders, int64(1), nil)

	response, err := uc.ListAll("paid", 1, 10)

	assert.NoError(t, err)
	assert.Len(t, response.Data, 1)
	assert.Equal(t, "Ana Torres", response.Data[0].UserName)
	assert.Equal(t, "ana@example.com", response.Data[0].UserEmail)
	assert.Equal(t, "paid", response.Data[0].Status)
	assert.Equal(t, int64(1), response.Total)
	orderRepo.AssertExpectations(t)
}

func TestOrderUseCase_ListAll_DefaultsPagination(t *testing.T) {
	orderRepo := new(mockOrderRepo)
	productRepo := new(mockProductRepo)
	uc := usecase.NewOrderUseCase(orderRepo, productRepo)

	orderRepo.On("FindAll", "", 1, 10).Return([]entity.Order{}, int64(0), nil)

	response, err := uc.ListAll("", 0, 0)

	assert.NoError(t, err)
	assert.Equal(t, 1, response.Page)
	assert.Equal(t, 10, response.Limit)
	orderRepo.AssertExpectations(t)
}
