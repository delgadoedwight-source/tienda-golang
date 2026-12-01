package handler

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/cleanarch/ecommerce-api/config"
	"github.com/cleanarch/ecommerce-api/delivery/http/dto"
	"github.com/cleanarch/ecommerce-api/delivery/http/middleware"
	"github.com/cleanarch/ecommerce-api/usecase"
	"github.com/gofiber/fiber/v3"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

const (
	// oauthStateCookie guarda temporalmente el state anti-CSRF del flujo OAuth.
	oauthStateCookie = "oauth_state"
	// oauthCookiePath limita la cookie de state a las rutas de Google.
	oauthCookiePath = "/auth/google"
	// oauthStateMaxAge es la vida máxima de la cookie de state (5 minutos).
	oauthStateMaxAge = 300
)

// googleUserInfo representa el perfil devuelto por el endpoint userinfo.
type googleUserInfo struct {
	Email         string `json:"email"`
	Name          string `json:"name"`
	VerifiedEmail bool   `json:"verified_email"`
	EmailVerified bool   `json:"email_verified"`
}

// GoogleAuthHandler gestiona el flujo OAuth 2.0 con Google.
type GoogleAuthHandler struct {
	authUseCase   *usecase.AuthUseCase
	oauthConfig   *oauth2.Config
	userInfoURL   string
	secureCookies bool
}

// NewGoogleAuthHandler crea el handler de Google OAuth.
func NewGoogleAuthHandler(cfg config.GoogleOAuthConfig, authUseCase *usecase.AuthUseCase, appEnv string) *GoogleAuthHandler {
	return &GoogleAuthHandler{
		authUseCase: authUseCase,
		oauthConfig: &oauth2.Config{
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			RedirectURL:  cfg.RedirectURL,
			Scopes: []string{
				"openid",
				"https://www.googleapis.com/auth/userinfo.email",
				"https://www.googleapis.com/auth/userinfo.profile",
			},
			Endpoint: google.Endpoint,
		},
		userInfoURL:   cfg.UserInfoURL,
		secureCookies: strings.EqualFold(appEnv, "production"),
	}
}

// Configured indica si las credenciales de Google están disponibles.
func (h *GoogleAuthHandler) Configured() bool {
	return h != nil && h.oauthConfig != nil &&
		h.oauthConfig.ClientID != "" && h.oauthConfig.ClientSecret != ""
}

// Login inicia el flujo OAuth: genera un state aleatorio, lo guarda en una
// cookie HttpOnly temporal y redirige a la pantalla de consentimiento.
func (h *GoogleAuthHandler) Login(c fiber.Ctx) error {
	if !h.Configured() {
		return c.Status(fiber.StatusServiceUnavailable).JSON(dto.ErrorResponse{Error: "google oauth is not configured"})
	}

	state, err := randomOAuthState()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse{Error: "could not start oauth flow"})
	}

	c.Cookie(&fiber.Cookie{
		Name:     oauthStateCookie,
		Value:    state,
		Path:     oauthCookiePath,
		HTTPOnly: true,
		SameSite: "Lax",
		Secure:   h.secureCookies,
		MaxAge:   oauthStateMaxAge,
	})

	return c.Redirect().To(h.oauthConfig.AuthCodeURL(state))
}

// Callback valida el state, intercambia el code, consulta el perfil de Google,
// hace upsert del usuario y deja la sesión en la cookie access_token.
func (h *GoogleAuthHandler) Callback(c fiber.Ctx) error {
	if !h.Configured() {
		return c.Status(fiber.StatusServiceUnavailable).JSON(dto.ErrorResponse{Error: "google oauth is not configured"})
	}

	state := c.Query("state")
	cookieState := c.Cookies(oauthStateCookie)
	h.clearStateCookie(c)

	if state == "" || cookieState == "" ||
		subtle.ConstantTimeCompare([]byte(state), []byte(cookieState)) != 1 {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: "invalid oauth state"})
	}

	if oauthError := c.Query("error"); oauthError != "" {
		return c.Redirect().To("/shop/login?error=oauth")
	}

	code := c.Query("code")
	if code == "" {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse{Error: "missing oauth code"})
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	token, err := h.oauthConfig.Exchange(ctx, code)
	if err != nil {
		return c.Redirect().To("/shop/login?error=oauth")
	}

	profile, err := h.fetchUserInfo(ctx, token)
	if err != nil || profile.Email == "" || !profile.verified() {
		return c.Redirect().To("/shop/login?error=oauth")
	}

	response, err := h.authUseCase.LoginWithGoogle(profile.Email, profile.Name)
	if err != nil {
		return c.Redirect().To("/shop/login?error=oauth")
	}

	c.Cookie(&fiber.Cookie{
		Name:     middleware.AccessTokenCookie,
		Value:    response.Token,
		Path:     "/",
		HTTPOnly: true,
		SameSite: "Lax",
		Secure:   h.secureCookies,
		MaxAge:   86400,
	})

	return c.Redirect().To("/shop")
}

// fetchUserInfo consulta el perfil del usuario autenticado en Google.
func (h *GoogleAuthHandler) fetchUserInfo(ctx context.Context, token *oauth2.Token) (*googleUserInfo, error) {
	client := h.oauthConfig.Client(ctx, token)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, h.userInfoURL, nil)
	if err != nil {
		return nil, err
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("google userinfo returned status %d", resp.StatusCode)
	}

	var profile googleUserInfo
	if err := json.NewDecoder(resp.Body).Decode(&profile); err != nil {
		return nil, err
	}
	return &profile, nil
}

// verified admite tanto el campo de userinfo v2 como el de OpenID Connect.
func (p *googleUserInfo) verified() bool {
	return p.VerifiedEmail || p.EmailVerified
}

// clearStateCookie elimina la cookie temporal del state.
func (h *GoogleAuthHandler) clearStateCookie(c fiber.Ctx) {
	c.Cookie(&fiber.Cookie{
		Name:     oauthStateCookie,
		Value:    "",
		Path:     oauthCookiePath,
		HTTPOnly: true,
		SameSite: "Lax",
		Secure:   h.secureCookies,
		MaxAge:   -1,
		Expires:  time.Now().Add(-time.Hour),
	})
}

// randomOAuthState genera un state criptográficamente seguro.
func randomOAuthState() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
