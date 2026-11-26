package unit

import (
	"testing"

	"github.com/cleanarch/ecommerce-api/delivery/http/dto"
	"github.com/cleanarch/ecommerce-api/domain"
	"github.com/cleanarch/ecommerce-api/entity"
	"github.com/cleanarch/ecommerce-api/pkg/jwt"
	"github.com/cleanarch/ecommerce-api/usecase"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// mockUserRepo es un mock manual de domain.UserRepository para pruebas.
type mockUserRepo struct {
	mock.Mock
}

func (m *mockUserRepo) Create(user *entity.User) error {
	args := m.Called(user)
	return args.Error(0)
}

func (m *mockUserRepo) FindByEmail(email string) (*entity.User, error) {
	args := m.Called(email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.User), args.Error(1)
}

func (m *mockUserRepo) FindByID(id uint) (*entity.User, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.User), args.Error(1)
}

func (m *mockUserRepo) FindAllWithOrderCount(name string, page, limit int) ([]domain.UserWithOrderCount, int64, error) {
	args := m.Called(name, page, limit)
	return args.Get(0).([]domain.UserWithOrderCount), args.Get(1).(int64), args.Error(2)
}

func TestAuthUseCase_Register_Success(t *testing.T) {
	repo := new(mockUserRepo)
	jwtManager := jwt.NewManager("test-secret", 24)
	uc := usecase.NewAuthUseCase(repo, jwtManager)

	req := &dto.RegisterRequest{
		Name:     "Test User",
		Email:    "test@example.com",
		Password: "password123",
	}

	// El email no existe
	repo.On("FindByEmail", req.Email).Return(nil, gorm.ErrRecordNotFound)
	// El create es exitoso
	repo.On("Create", mock.MatchedBy(func(u *entity.User) bool {
		return u.Email == req.Email && u.Name == req.Name && u.Role == entity.RoleCustomer
	})).Return(nil)

	user, err := uc.Register(req)

	assert.NoError(t, err)
	assert.NotNil(t, user)
	assert.Equal(t, req.Name, user.Name)
	assert.Equal(t, req.Email, user.Email)
	assert.Equal(t, entity.RoleCustomer, user.Role)
	repo.AssertExpectations(t)
}

func TestAuthUseCase_Register_EmailAlreadyExists(t *testing.T) {
	repo := new(mockUserRepo)
	jwtManager := jwt.NewManager("test-secret", 24)
	uc := usecase.NewAuthUseCase(repo, jwtManager)

	req := &dto.RegisterRequest{
		Name:     "Test User",
		Email:    "existing@example.com",
		Password: "password123",
	}

	existing := &entity.User{ID: 1, Email: req.Email}
	repo.On("FindByEmail", req.Email).Return(existing, nil)

	user, err := uc.Register(req)

	assert.Error(t, err)
	assert.Nil(t, user)
	assert.Equal(t, "email already registered", err.Error())
	repo.AssertExpectations(t)
}

func TestAuthUseCase_Login_Success(t *testing.T) {
	repo := new(mockUserRepo)
	jwtManager := jwt.NewManager("test-secret", 24)
	uc := usecase.NewAuthUseCase(repo, jwtManager)

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	storedUser := &entity.User{
		ID:       1,
		Name:     "Test User",
		Email:    "test@example.com",
		Password: string(hashedPassword),
		Role:     entity.RoleCustomer,
	}

	req := &dto.LoginRequest{
		Email:    "test@example.com",
		Password: "password123",
	}

	repo.On("FindByEmail", req.Email).Return(storedUser, nil)

	response, err := uc.Login(req)

	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.NotEmpty(t, response.Token)
	assert.Equal(t, storedUser.Email, response.User.Email)

	// Verificar que el token generado es válido
	claims, err := jwtManager.Validate(response.Token)
	assert.NoError(t, err)
	assert.Equal(t, storedUser.ID, claims.UserID)
	repo.AssertExpectations(t)
}

func TestAuthUseCase_Login_InvalidCredentials(t *testing.T) {
	repo := new(mockUserRepo)
	jwtManager := jwt.NewManager("test-secret", 24)
	uc := usecase.NewAuthUseCase(repo, jwtManager)

	req := &dto.LoginRequest{
		Email:    "nonexistent@example.com",
		Password: "password123",
	}

	repo.On("FindByEmail", req.Email).Return(nil, gorm.ErrRecordNotFound)

	response, err := uc.Login(req)

	assert.Error(t, err)
	assert.Nil(t, response)
	assert.Equal(t, "invalid credentials", err.Error())
	repo.AssertExpectations(t)
}

func TestAuthUseCase_ListUsers_Success(t *testing.T) {
	repo := new(mockUserRepo)
	jwtManager := jwt.NewManager("test-secret", 24)
	uc := usecase.NewAuthUseCase(repo, jwtManager)

	users := []domain.UserWithOrderCount{
		{
			User:       entity.User{ID: 1, Name: "Ana Torres", Email: "ana@example.com", Role: entity.RoleCustomer},
			OrderCount: 3,
		},
		{
			User:       entity.User{ID: 2, Name: "Luis Paz", Email: "luis@example.com", Role: entity.RoleAdmin},
			OrderCount: 0,
		},
	}

	repo.On("FindAllWithOrderCount", "a", 1, 10).Return(users, int64(2), nil)

	response, err := uc.ListUsers("a", 1, 10)

	assert.NoError(t, err)
	assert.Len(t, response.Data, 2)
	assert.Equal(t, "Ana Torres", response.Data[0].Name)
	assert.Equal(t, int64(3), response.Data[0].OrderCount)
	assert.Equal(t, int64(2), response.Total)
	assert.Equal(t, 1, response.Page)
	assert.Equal(t, 10, response.Limit)
	repo.AssertExpectations(t)
}

func TestAuthUseCase_ListUsers_DefaultsPagination(t *testing.T) {
	repo := new(mockUserRepo)
	jwtManager := jwt.NewManager("test-secret", 24)
	uc := usecase.NewAuthUseCase(repo, jwtManager)

	repo.On("FindAllWithOrderCount", "", 1, 10).Return([]domain.UserWithOrderCount{}, int64(0), nil)

	response, err := uc.ListUsers("", 0, 0)

	assert.NoError(t, err)
	assert.Equal(t, 1, response.Page)
	assert.Equal(t, 10, response.Limit)
	repo.AssertExpectations(t)
}
