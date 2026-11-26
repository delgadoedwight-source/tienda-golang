package dto

import "time"

// RegisterRequest body para el registro de usuario.
// @Description Datos necesarios para registrar un nuevo usuario
type RegisterRequest struct {
	Name     string `json:"name" example:"Juan Pérez" validate:"required,min=2,max=100"`
	Email    string `json:"email" example:"juan@example.com" validate:"required,email"`
	Password string `json:"password" example:"secret123" validate:"required,min=6"`
}

// LoginRequest body para el inicio de sesión.
// @Description Credenciales para autenticar un usuario
type LoginRequest struct {
	Email    string `json:"email" example:"juan@example.com" validate:"required,email"`
	Password string `json:"password" example:"secret123" validate:"required"`
}

// LoginResponse respuesta con el token JWT.
// @Description Token de acceso generado tras la autenticación
type LoginResponse struct {
	Token string       `json:"token" example:"eyJhbGciOiJIUzI1NiIs..."`
	User  UserResponse `json:"user"`
}

// UserResponse datos públicos de un usuario.
// @Description Información del usuario sin datos sensibles
type UserResponse struct {
	ID    uint   `json:"id" example:"1"`
	Name  string `json:"name" example:"Juan Pérez"`
	Email string `json:"email" example:"juan@example.com"`
	Role  string `json:"role" example:"admin"`
}

// UserWithOrderCountResponse usuario junto con su cantidad de órdenes.
// @Description Usuario registrado y total de órdenes asociadas
type UserWithOrderCountResponse struct {
	ID         uint      `json:"id" example:"1"`
	Name       string    `json:"name" example:"Juan Pérez"`
	Email      string    `json:"email" example:"juan@example.com"`
	Role       string    `json:"role" example:"customer"`
	OrderCount int64     `json:"order_count" example:"3"`
	CreatedAt  time.Time `json:"created_at"`
}

// UserListResponse lista paginada de usuarios.
// @Description Usuarios registrados con conteo de órdenes
type UserListResponse struct {
	Data  []UserWithOrderCountResponse `json:"data"`
	Total int64                        `json:"total"`
	Page  int                          `json:"page"`
	Limit int                          `json:"limit"`
}

// ErrorResponse respuesta estándar de error.
// @Description Estructura uniforme para errores de la API
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}
