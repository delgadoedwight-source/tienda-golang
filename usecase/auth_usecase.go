package usecase

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/cleanarch/ecommerce-api/delivery/http/dto"
	"github.com/cleanarch/ecommerce-api/domain"
	"github.com/cleanarch/ecommerce-api/entity"
	"github.com/cleanarch/ecommerce-api/pkg/jwt"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const (
	// bcryptCost es el coste exigido para el hash de contraseñas.
	bcryptCost = 12
	// maxLoginAttempts es el número de fallos consecutivos que bloquea la cuenta.
	maxLoginAttempts = 3
	// lockDuration es el tiempo exacto que permanece bloqueada una cuenta.
	lockDuration = 5 * time.Minute
)

// ErrInvalidCredentials se devuelve cuando el email o la contraseña no son válidos.
var ErrInvalidCredentials = errors.New("invalid credentials")

// AccountLockedError indica que la cuenta está bloqueada temporalmente.
type AccountLockedError struct {
	RetryAfter time.Duration
}

func (e *AccountLockedError) Error() string {
	return "account locked"
}

// AuthUseCase contiene la lógica de negocio de autenticación.
type AuthUseCase struct {
	userRepo    domain.UserRepository
	jwtManager  *jwt.Manager
	adminEmails map[string]struct{}
}

// NewAuthUseCase crea una nueva instancia de AuthUseCase. Los emails indicados
// en adminEmails reciben el rol admin al autenticarse con Google.
func NewAuthUseCase(userRepo domain.UserRepository, jwtManager *jwt.Manager, adminEmails ...string) *AuthUseCase {
	admins := make(map[string]struct{}, len(adminEmails))
	for _, email := range adminEmails {
		email = normalizeEmail(email)
		if email != "" {
			admins[email] = struct{}{}
		}
	}

	return &AuthUseCase{
		userRepo:    userRepo,
		jwtManager:  jwtManager,
		adminEmails: admins,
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

	// Hashear la contraseña con bcrypt (coste 12)
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcryptCost)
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

// Login autentica al usuario aplicando el bloqueo estándar: tres fallos
// consecutivos bloquean la cuenta durante cinco minutos. Mientras esté
// bloqueada no se evalúa la contraseña.
func (uc *AuthUseCase) Login(req *dto.LoginRequest) (*dto.LoginResponse, error) {
	user, err := uc.userRepo.FindByEmail(req.Email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	now := time.Now()

	// Cuenta bloqueada: responder sin comparar la contraseña.
	if user.LockedUntil != nil && now.Before(*user.LockedUntil) {
		return nil, &AccountLockedError{RetryAfter: user.LockedUntil.Sub(now)}
	}

	// Bloqueo expirado: reiniciar el contador antes de evaluar credenciales.
	if user.LockedUntil != nil && !now.Before(*user.LockedUntil) {
		user.LockedUntil = nil
		user.FailedLoginAttempts = 0
		if err := uc.userRepo.Update(user); err != nil {
			return nil, err
		}
	}

	// Comparar la contraseña proporcionada con el hash almacenado.
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		user.FailedLoginAttempts++
		if user.FailedLoginAttempts >= maxLoginAttempts {
			lockedUntil := now.Add(lockDuration)
			user.LockedUntil = &lockedUntil
		}
		if err := uc.userRepo.Update(user); err != nil {
			return nil, err
		}
		return nil, ErrInvalidCredentials
	}

	// Login correcto: reiniciar el contador de fallos.
	if user.FailedLoginAttempts != 0 || user.LockedUntil != nil {
		user.FailedLoginAttempts = 0
		user.LockedUntil = nil
		if err := uc.userRepo.Update(user); err != nil {
			return nil, err
		}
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

// LoginWithGoogle hace upsert del usuario autenticado por Google y emite el
// mismo formato de JWT que el login local. Los emails incluidos en
// ADMIN_EMAILS reciben el rol admin; el resto conserva el rol de la aplicación.
func (uc *AuthUseCase) LoginWithGoogle(email, name string) (*dto.LoginResponse, error) {
	email = normalizeEmail(email)
	if email == "" {
		return nil, errors.New("google account without email")
	}

	user, err := uc.userRepo.FindByEmail(email)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	role := entity.RoleCustomer
	if uc.isAdminEmail(email) {
		role = entity.RoleAdmin
	}

	if user == nil {
		// Las cuentas OAuth no tienen contraseña utilizable; se guarda un hash
		// aleatorio para que el login local nunca pueda coincidir.
		randomHash, err := randomPasswordHash()
		if err != nil {
			return nil, err
		}

		user = &entity.User{
			Name:     name,
			Email:    email,
			Password: randomHash,
			Role:     role,
		}
		if err := uc.userRepo.Create(user); err != nil {
			return nil, err
		}
	} else {
		changed := false
		if name != "" && user.Name != name {
			user.Name = name
			changed = true
		}
		// Solo se promueve a admin; nunca se degrada una cuenta existente.
		if role == entity.RoleAdmin && user.Role != entity.RoleAdmin {
			user.Role = entity.RoleAdmin
			changed = true
		}
		if changed {
			if err := uc.userRepo.Update(user); err != nil {
				return nil, err
			}
		}
	}

	token, err := uc.jwtManager.Generate(user.ID, user.Email, user.Role)
	if err != nil {
		return nil, err
	}

	return &dto.LoginResponse{
		Token: token,
		User:  *toUserResponse(user),
	}, nil
}

// isAdminEmail indica si el email pertenece a la lista de administradores.
func (uc *AuthUseCase) isAdminEmail(email string) bool {
	_, ok := uc.adminEmails[normalizeEmail(email)]
	return ok
}

// normalizeEmail unifica el formato usado en las comparaciones de emails.
func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// randomPasswordHash genera un hash bcrypt de una contraseña aleatoria.
func randomPasswordHash() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(hex.EncodeToString(buf)), bcryptCost)
	if err != nil {
		return "", err
	}
	return string(hashed), nil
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
