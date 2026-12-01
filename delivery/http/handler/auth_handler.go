package handler

import (
	"errors"
	"strconv"

	"github.com/cleanarch/ecommerce-api/delivery/http/dto"
	"github.com/cleanarch/ecommerce-api/usecase"
	"github.com/gofiber/fiber/v3"
)

// AuthHandler maneja las peticiones HTTP de autenticación.
type AuthHandler struct {
	authUseCase *usecase.AuthUseCase
}

// NewAuthHandler crea una nueva instancia de AuthHandler.
func NewAuthHandler(authUseCase *usecase.AuthUseCase) *AuthHandler {
	return &AuthHandler{authUseCase: authUseCase}
}

// swagger:route POST /api/v1/auth/register auth registerUser
//
// Crea una nueva cuenta de usuario.
//
//	Responses:
//	  201: userResponse
//	  400: errorResponse
//	  409: errorResponse
func (h *AuthHandler) Register(c fiber.Ctx) error {
	var req dto.RegisterRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: "invalid request body"})
	}

	// Validación manual de campos requeridos
	if req.Name == "" || req.Email == "" || req.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: "name, email and password are required"})
	}
	if len(req.Password) < 6 {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: "password must be at least 6 characters"})
	}

	user, err := h.authUseCase.Register(&req)
	if err != nil {
		if err.Error() == "email already registered" {
			return c.Status(fiber.StatusConflict).JSON(dto.ErrorResponse{Error: err.Error()})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{Error: err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(user)
}

// swagger:route POST /api/v1/auth/login auth loginUser
//
// Autentica un usuario y retorna un token JWT.
//
//	Responses:
//	  200: loginResponse
//	  400: errorResponse
//	  401: errorResponse
func (h *AuthHandler) Login(c fiber.Ctx) error {
	var req dto.LoginRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: "invalid request body"})
	}

	if req.Email == "" || req.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: "email and password are required"})
	}

	response, err := h.authUseCase.Login(&req)
	if err != nil {
		var locked *usecase.AccountLockedError
		if errors.As(err, &locked) {
			retryAfter := int(locked.RetryAfter.Seconds())
			if retryAfter < 1 {
				retryAfter = 1
			}
			c.Set(fiber.HeaderRetryAfter, strconv.Itoa(retryAfter))
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error":       "account locked",
				"message":     "account locked, try again later",
				"retry_after": retryAfter,
			})
		}
		return c.Status(fiber.StatusUnauthorized).JSON(dto.ErrorResponse{Error: err.Error()})
	}

	return c.Status(fiber.StatusOK).JSON(response)
}
