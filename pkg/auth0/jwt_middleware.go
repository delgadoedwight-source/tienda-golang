package auth0

import (
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/cleanarch/ecommerce-api/delivery/http/dto"
	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
)

// Config configuración del validador Auth0.
type Config struct {
	Domain   string
	Audience string
	Issuer   string
	JWKSURL  string
}

// Middleware valida tokens JWT emitidos por Auth0 usando JWKS (RS256).
type Middleware struct {
	config Config
	client *http.Client
	mu     sync.RWMutex
	keys   map[string]*rsa.PublicKey
}

// NewMiddleware crea una nueva instancia del middleware Auth0.
func NewMiddleware(cfg Config) *Middleware {
	return &Middleware{
		config: cfg,
		client: &http.Client{Timeout: 10 * time.Second},
		keys:   make(map[string]*rsa.PublicKey),
	}
}

type jwks struct {
	Keys []jwk `json:"keys"`
}

type jwk struct {
	Kty string `json:"kty"`
	Kid string `json:"kid"`
	Use string `json:"use"`
	Alg string `json:"alg"`
	N   string `json:"n"`
	E   string `json:"e"`
}

func (m *Middleware) getKey(kid string) (*rsa.PublicKey, error) {
	m.mu.RLock()
	if key, ok := m.keys[kid]; ok {
		m.mu.RUnlock()
		return key, nil
	}
	m.mu.RUnlock()

	if err := m.refreshKeys(); err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()
	key, ok := m.keys[kid]
	if !ok {
		return nil, errors.New("signing key not found")
	}
	return key, nil
}

func (m *Middleware) refreshKeys() error {
	jwksURL := m.config.JWKSURL
	if jwksURL == "" && m.config.Domain != "" {
		jwksURL = "https://" + m.config.Domain + "/.well-known/jwks.json"
	}
	if jwksURL == "" {
		return errors.New("jwks url not configured")
	}

	resp, err := m.client.Get(jwksURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var jwks jwks
	if err := json.NewDecoder(resp.Body).Decode(&jwks); err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	for _, k := range jwks.Keys {
		if k.Kty != "RSA" || k.Kid == "" {
			continue
		}
		pub, err := parseRSAPublicKey(k.N, k.E)
		if err == nil {
			m.keys[k.Kid] = pub
		}
	}
	return nil
}

func parseRSAPublicKey(nStr, eStr string) (*rsa.PublicKey, error) {
	nBytes, err := base64.RawURLEncoding.DecodeString(nStr)
	if err != nil {
		nBytes, err = base64.URLEncoding.DecodeString(nStr)
		if err != nil {
			return nil, err
		}
	}
	eBytes, err := base64.RawURLEncoding.DecodeString(eStr)
	if err != nil {
		eBytes, err = base64.URLEncoding.DecodeString(eStr)
		if err != nil {
			return nil, err
		}
	}

	n := new(big.Int).SetBytes(nBytes)
	var e int
	for _, b := range eBytes {
		e = e*256 + int(b)
	}

	return &rsa.PublicKey{N: n, E: e}, nil
}

// AuthMiddleware rechaza solicitudes sin token válido usando JWKS de Auth0 (RS256).
func (m *Middleware) AuthMiddleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(dto.ErrorResponse{Error: "missing authorization header"})
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			return c.Status(fiber.StatusUnauthorized).JSON(dto.ErrorResponse{Error: "invalid authorization header format"})
		}

		tokenString := parts[1]
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
				return nil, errors.New("unexpected signing method")
			}
			kid, ok := token.Header["kid"].(string)
			if !ok || kid == "" {
				return nil, errors.New("missing kid in token header")
			}
			return m.getKey(kid)
		})
		if err != nil || !token.Valid {
			return c.Status(fiber.StatusUnauthorized).JSON(dto.ErrorResponse{Error: "invalid or expired token"})
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			return c.Status(fiber.StatusUnauthorized).JSON(dto.ErrorResponse{Error: "invalid token claims"})
		}

		if m.config.Issuer != "" {
			if iss, ok := claims["iss"].(string); !ok || iss != m.config.Issuer {
				return c.Status(fiber.StatusUnauthorized).JSON(dto.ErrorResponse{Error: "invalid token issuer"})
			}
		}
		if m.config.Audience != "" {
			audValid := false
			switch v := claims["aud"].(type) {
			case string:
				audValid = v == m.config.Audience
			case []interface{}:
				for _, a := range v {
					if s, ok := a.(string); ok && s == m.config.Audience {
						audValid = true
						break
					}
				}
			}
			if !audValid {
				return c.Status(fiber.StatusUnauthorized).JSON(dto.ErrorResponse{Error: "invalid token audience"})
			}
		}

		if sub, ok := claims["sub"].(string); ok {
			c.Locals("auth0_sub", sub)
		}
		if email, ok := claims["email"].(string); ok {
			c.Locals("email", email)
		} else if email, ok := claims["https://example.com/email"].(string); ok {
			c.Locals("email", email)
		}
		c.Locals("claims", claims)

		return c.Next()
	}
}
