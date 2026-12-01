package config

import (
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// Auth0Config contiene la configuración para validar tokens de Auth0.
type Auth0Config struct {
	Domain   string
	Audience string
	Issuer   string
	JWKSURL  string
}

// GoogleOAuthConfig contiene las credenciales y endpoints de Google OAuth 2.0.
type GoogleOAuthConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
	UserInfoURL  string
}

// Config centraliza toda la configuración de la aplicación.
type Config struct {
	AppPort          string
	AppEnv           string
	DB               DBConfig
	JWTSecret        string
	JWTExpirationHrs int
	Auth0            Auth0Config
	Google           GoogleOAuthConfig
	AdminEmails      []string
}

// DBConfig contiene los parámetros de conexión a la base de datos.
type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

// Load lee la configuración desde variables de entorno (y .env si existe).
func Load() *Config {
	// Cargar .env si existe (no falla si no está presente)
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	auth0Domain := getEnv("AUTH0_DOMAIN", "dev-vj3w6ldfmo44f7bf.us.auth0.com")
	issuer := getEnv("AUTH0_ISSUER", "fkQ9SICzcYdFfS38pgKWR4xde1XXlha5")
	if issuer == "" && auth0Domain != "" {
		issuer = "https://" + auth0Domain + "/"
	}
	jwksURL := getEnv("AUTH0_JWKS_URL", "")
	if jwksURL == "" && auth0Domain != "" {
		jwksURL = "https://" + auth0Domain + "/.well-known/jwks.json"
	}

	return &Config{
		AppPort: getEnv("APP_PORT", "3000"),
		AppEnv:  getEnv("APP_ENV", "development"),
		DB: DBConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "postgres"),
			DBName:   getEnv("DB_NAME", "ecommerce"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		JWTSecret:        getEnv("JWT_SECRET", "default-secret-key"),
		JWTExpirationHrs: getEnvAsInt("JWT_EXPIRATION_HOURS", 24),
		Auth0: Auth0Config{
			Domain:   auth0Domain,
			Audience: getEnv("AUTH0_AUDIENCE", ""),
			Issuer:   issuer,
			JWKSURL:  jwksURL,
		},
		Google: GoogleOAuthConfig{
			ClientID:     getEnv("GOOGLE_CLIENT_ID", ""),
			ClientSecret: getEnv("GOOGLE_CLIENT_SECRET", ""),
			RedirectURL:  getEnv("GOOGLE_REDIRECT_URL", "http://localhost:3000/auth/google/callback"),
			UserInfoURL:  getEnv("GOOGLE_USERINFO_URL", "https://www.googleapis.com/oauth2/v2/userinfo"),
		},
		AdminEmails: getEnvList("ADMIN_EMAILS"),
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getEnvAsInt(key string, fallback int) int {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil {
			return parsed
		}
	}
	return fallback
}

// getEnvList lee una lista separada por comas, normalizando espacios y mayúsculas.
func getEnvList(key string) []string {
	raw := os.Getenv(key)
	if raw == "" {
		return nil
	}

	parts := strings.Split(raw, ",")
	values := make([]string, 0, len(parts))
	for _, part := range parts {
		value := strings.ToLower(strings.TrimSpace(part))
		if value != "" {
			values = append(values, value)
		}
	}
	return values
}
