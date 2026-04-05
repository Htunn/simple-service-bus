package auth

import (
	"context"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/htunn/simple-service-bus/pkg/message"
)

func TestAuth_APIKey_Valid(t *testing.T) {
	cfg := &Config{
		Type: "apikey",
		APIKeys: map[string]bool{
			"valid-key": true,
		},
	}

	mw := New(cfg)

	handler := func(ctx context.Context, msg *message.Message) error {
		return nil
	}

	wrapped := mw(handler)

	msg := message.NewMessage([]byte("test"))
	msg.Headers["Authorization"] = "valid-key"

	err := wrapped(context.Background(), msg)
	if err != nil {
		t.Fatalf("Expected success with valid API key: %v", err)
	}

	// Check metadata
	if authType, ok := msg.Metadata["auth_type"].(string); !ok || authType != "apikey" {
		t.Error("Expected auth_type metadata")
	}
}

func TestAuth_APIKey_Invalid(t *testing.T) {
	cfg := &Config{
		Type: "apikey",
		APIKeys: map[string]bool{
			"valid-key": true,
		},
	}

	mw := New(cfg)

	handler := func(ctx context.Context, msg *message.Message) error {
		return nil
	}

	wrapped := mw(handler)

	msg := message.NewMessage([]byte("test"))
	msg.Headers["Authorization"] = "invalid-key"

	err := wrapped(context.Background(), msg)
	if err == nil {
		t.Fatal("Expected error with invalid API key")
	}

	if err.Error() != "invalid API key" {
		t.Errorf("Unexpected error: %v", err)
	}
}

func TestAuth_APIKey_Missing(t *testing.T) {
	cfg := &Config{
		Type:    "apikey",
		APIKeys: map[string]bool{},
	}

	mw := New(cfg)

	handler := func(ctx context.Context, msg *message.Message) error {
		return nil
	}

	wrapped := mw(handler)

	msg := message.NewMessage([]byte("test"))
	// No Authorization header

	err := wrapped(context.Background(), msg)
	if err == nil {
		t.Fatal("Expected error with missing token")
	}

	if err.Error() != "missing authentication token" {
		t.Errorf("Unexpected error: %v", err)
	}
}

func TestAuth_JWT_Valid(t *testing.T) {
	secret := []byte("test-secret")
	cfg := &Config{
		Type:      "jwt",
		JWTSecret: secret,
	}

	// Create valid token
	claims := jwt.MapClaims{
		"sub": "user123",
		"exp": time.Now().Add(1 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, _ := token.SignedString(secret)

	mw := New(cfg)

	handler := func(ctx context.Context, msg *message.Message) error {
		return nil
	}

	wrapped := mw(handler)

	msg := message.NewMessage([]byte("test"))
	msg.Headers["Authorization"] = "Bearer " + tokenString

	err := wrapped(context.Background(), msg)
	if err != nil {
		t.Fatalf("Expected success with valid JWT: %v", err)
	}

	// Check claims in metadata
	if authClaims, ok := msg.Metadata["auth_claims"].(jwt.MapClaims); !ok {
		t.Error("Expected auth_claims in metadata")
	} else if authClaims["sub"] != "user123" {
		t.Error("Expected sub claim in metadata")
	}
}

func TestAuth_JWT_Expired(t *testing.T) {
	secret := []byte("test-secret")
	cfg := &Config{
		Type:      "jwt",
		JWTSecret: secret,
	}

	// Create expired token
	claims := jwt.MapClaims{
		"sub": "user123",
		"exp": time.Now().Add(-1 * time.Hour).Unix(), // Expired
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, _ := token.SignedString(secret)

	mw := New(cfg)

	handler := func(ctx context.Context, msg *message.Message) error {
		return nil
	}

	wrapped := mw(handler)

	msg := message.NewMessage([]byte("test"))
	msg.Headers["Authorization"] = "Bearer " + tokenString

	err := wrapped(context.Background(), msg)
	if err == nil {
		t.Fatal("Expected error with expired JWT")
	}
}

func TestAuth_JWT_CustomValidator(t *testing.T) {
	secret := []byte("test-secret")
	cfg := &Config{
		Type:      "jwt",
		JWTSecret: secret,
		JWTClaimsValidator: func(claims jwt.MapClaims) error {
			if role, ok := claims["role"].(string); !ok || role != "admin" {
				return jwt.ErrTokenInvalidClaims
			}
			return nil
		},
	}

	// Create token without admin role
	claims := jwt.MapClaims{
		"sub":  "user123",
		"role": "user",
		"exp":  time.Now().Add(1 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, _ := token.SignedString(secret)

	mw := New(cfg)

	handler := func(ctx context.Context, msg *message.Message) error {
		return nil
	}

	wrapped := mw(handler)

	msg := message.NewMessage([]byte("test"))
	msg.Headers["Authorization"] = "Bearer " + tokenString

	err := wrapped(context.Background(), msg)
	if err == nil {
		t.Fatal("Expected error with custom validation")
	}
}

func TestAuth_Basic_Valid(t *testing.T) {
	cfg := &Config{
		Type: "basic",
		BasicUsers: map[string]string{
			"admin": "password123",
		},
	}

	mw := New(cfg)

	handler := func(ctx context.Context, msg *message.Message) error {
		return nil
	}

	wrapped := mw(handler)

	msg := message.NewMessage([]byte("test"))
	msg.Headers["Authorization"] = "Basic admin:password123"

	err := wrapped(context.Background(), msg)
	if err != nil {
		t.Fatalf("Expected success with valid basic auth: %v", err)
	}

	// Check metadata
	if username, ok := msg.Metadata["auth_user"].(string); !ok || username != "admin" {
		t.Error("Expected auth_user in metadata")
	}
}

func TestAuth_Basic_Invalid(t *testing.T) {
	cfg := &Config{
		Type: "basic",
		BasicUsers: map[string]string{
			"admin": "password123",
		},
	}

	mw := New(cfg)

	handler := func(ctx context.Context, msg *message.Message) error {
		return nil
	}

	wrapped := mw(handler)

	msg := message.NewMessage([]byte("test"))
	msg.Headers["Authorization"] = "Basic admin:wrongpassword"

	err := wrapped(context.Background(), msg)
	if err == nil {
		t.Fatal("Expected error with invalid password")
	}
}
