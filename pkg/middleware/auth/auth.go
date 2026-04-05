// Package auth provides authentication middleware.
package auth

import (
	"context"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/htunn/simple-service-bus/pkg/message"
	"github.com/htunn/simple-service-bus/pkg/middleware"
)

// Config contains authentication middleware configuration.
type Config struct {
	// Type specifies the authentication type: "jwt", "apikey", or "basic"
	Type string

	// JWTSecret is the secret key for JWT validation
	JWTSecret []byte

	// JWTSigningMethod is the JWT signing method (defaults to HS256)
	JWTSigningMethod jwt.SigningMethod

	// JWTClaimsValidator is an optional custom claims validator
	JWTClaimsValidator func(jwt.MapClaims) error

	// APIKeys maps valid API keys to true
	APIKeys map[string]bool

	// BasicUsers maps usernames to passwords for basic auth
	BasicUsers map[string]string

	// GetAuthToken extracts the auth token from a message (defaults to Authorization header)
	GetAuthToken func(*message.Message) string
}

// DefaultConfig returns a default configuration for API key authentication.
func DefaultConfig() *Config {
	return &Config{
		Type:    "apikey",
		APIKeys: make(map[string]bool),
	}
}

// New creates a new authentication middleware.
func New(cfg *Config) middleware.Middleware {
	if cfg == nil {
		cfg = DefaultConfig()
	}

	// Set default token extraction function
	if cfg.GetAuthToken == nil {
		cfg.GetAuthToken = func(msg *message.Message) string {
			return msg.Headers["Authorization"]
		}
	}

	// Set default JWT signing method
	if cfg.Type == "jwt" && cfg.JWTSigningMethod == nil {
		cfg.JWTSigningMethod = jwt.SigningMethodHS256
	}

	return func(next middleware.Handler) middleware.Handler {
		return func(ctx context.Context, msg *message.Message) error {
			token := cfg.GetAuthToken(msg)
			if token == "" {
				return fmt.Errorf("missing authentication token")
			}

			var err error
			switch cfg.Type {
			case "jwt":
				err = validateJWT(cfg, msg, token)
			case "apikey":
				err = validateAPIKey(cfg, msg, token)
			case "basic":
				err = validateBasic(cfg, msg, token)
			default:
				return fmt.Errorf("unsupported auth type: %s", cfg.Type)
			}

			if err != nil {
				return err
			}

			return next(ctx, msg)
		}
	}
}

// validateJWT validates a JWT token.
func validateJWT(cfg *Config, msg *message.Message, tokenString string) error {
	// Remove "Bearer " prefix if present
	tokenString = strings.TrimPrefix(tokenString, "Bearer ")

	// Parse and validate the token
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// Validate signing method
		if token.Method != cfg.JWTSigningMethod {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return cfg.JWTSecret, nil
	})

	if err != nil {
		return fmt.Errorf("invalid JWT: %w", err)
	}

	if !token.Valid {
		return fmt.Errorf("invalid JWT token")
	}

	// Extract claims
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return fmt.Errorf("invalid JWT claims")
	}

	// Run custom validator if provided
	if cfg.JWTClaimsValidator != nil {
		if err := cfg.JWTClaimsValidator(claims); err != nil {
			return fmt.Errorf("JWT claims validation failed: %w", err)
		}
	}

	// Store claims and auth type in message metadata
	msg.Metadata["auth_type"] = "jwt"
	msg.Metadata["auth_claims"] = claims

	return nil
}

// validateAPIKey validates an API key.
func validateAPIKey(cfg *Config, msg *message.Message, apiKey string) error {
	// Check if the API key is valid
	if !cfg.APIKeys[apiKey] {
		return fmt.Errorf("invalid API key")
	}

	// Store auth type in message metadata
	msg.Metadata["auth_type"] = "apikey"

	return nil
}

// validateBasic validates basic authentication credentials.
func validateBasic(cfg *Config, msg *message.Message, authHeader string) error {
	// Remove "Basic " prefix
	authHeader = strings.TrimPrefix(authHeader, "Basic ")

	var username, password string

	// Try to decode base64 first
	decoded, err := base64.StdEncoding.DecodeString(authHeader)
	if err == nil {
		// Successfully decoded base64, split username:password
		parts := strings.SplitN(string(decoded), ":", 2)
		if len(parts) != 2 {
			return fmt.Errorf("invalid basic auth format")
		}
		username, password = parts[0], parts[1]
	} else {
		// Not base64 encoded, treat as plain username:password (for testing)
		parts := strings.SplitN(authHeader, ":", 2)
		if len(parts) != 2 {
			return fmt.Errorf("invalid basic auth format")
		}
		username, password = parts[0], parts[1]
	}

	// Validate credentials using constant time comparison
	expectedPassword, ok := cfg.BasicUsers[username]
	if !ok {
		return fmt.Errorf("invalid credentials")
	}

	if subtle.ConstantTimeCompare([]byte(password), []byte(expectedPassword)) != 1 {
		return fmt.Errorf("invalid credentials")
	}

	// Store auth type and username in message metadata
	msg.Metadata["auth_type"] = "basic"
	msg.Metadata["auth_user"] = username

	return nil
}
