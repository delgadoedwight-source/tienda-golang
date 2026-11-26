package usecase

import (
	"errors"

	"github.com/cleanarch/ecommerce-api/delivery/http/dto"
	"github.com/cleanarch/ecommerce-api/domain"
	"github.com/cleanarch/ecommerce-api/entity"
	"github.com/cleanarch/ecommerce-api/pkg/jwt"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// AuthUseCase contiene la lógica de negocio de autenticación.
type AuthUseCase struct {
	userRepo   domain.UserRepository
	jwtManager *jwt.Manager
}

// NewAuthUseCase crea una nueva instancia de AuthUseCase.
func NewAuthUseCase(userRepo domain.UserRepository, jwtManager *jwt.Manager) *AuthUseCase {
	return &AuthUseCase{
		userRepo:   userRepo,
		jwtManager: jwtManager,
	}
}

// Register registra un nuevo usuario con contraseña hasheada.
func (uc *AuthUseCase) Register(req *dto.RegisterRequest) (*dto.UserResponse, error) {
	// Verificar que el email no esté registrado
	existing, err := uc.userRepo.FindByEmail(req.Email)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("email already registered")
	}

	// Hashear la contraseña con bcrypt
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &entity.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: string(hashedPassword),
		Role:     entity.RoleCustomer,
	}

	if err := uc.userRepo.Create(user); err != nil {
		return nil, err
	}

	return toUserResponse(user), nil
}

// ListUsers retorna usuarios paginados con su cantidad de órdenes,
// filtrando opcionalmente por nombre.
func (uc *AuthUseCase) ListUsers(name string, page, limit int) (*dto.UserListResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	users, total, err := uc.userRepo.FindAllWithOrderCount(name, page, limit)
	if err != nil {
		return nil, err
	}

	data := make([]dto.UserWithOrderCountResponse, len(users))
	for i, item := range users {
		data[i] = dto.UserWithOrderCountResponse{
			ID:         item.User.ID,
			Name:       item.User.Name,
			Email:      item.User.Email,
			Role:       item.User.Role,
			OrderCount: item.OrderCount,
			CreatedAt:  item.User.CreatedAt,
		}
	}

	return &dto.UserListResponse{
		Data:  data,
		Total: total,
		Page:  page,
		Limit: limit,
	}, nil
}

// Login autentica al usuario y retorna un token JWT.
func (uc *AuthUseCase) Login(req *dto.LoginRequest) (*dto.LoginResponse, error) {
	user, err := uc.userRepo.FindByEmail(req.Email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("invalid credentials")
		}
		return nil, err
	}

	// Comparar la contraseña proporcionada con el hash almacenado
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, errors.New("invalid credentials")
	}

	// Generar el token JWT
	token, err := uc.jwtManager.Generate(user.ID, user.Email, user.Role)
	if err != nil {
		return nil, err
	}

	return &dto.LoginResponse{
		Token: token,
		User:  *toUserResponse(user),
	}, nil
}

// toUserResponse convierte la entidad usuario al DTO público.
func toUserResponse(user *entity.User) *dto.UserResponse {
	return &dto.UserResponse{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
		Role:  user.Role,
	}
}
