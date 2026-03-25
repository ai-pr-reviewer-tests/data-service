package auth

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const UserContextKey contextKey = "user"

type Claims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

type KeyValidator interface {
	ValidateKey(ctx context.Context, key string) (bool, error)
}

type Middleware struct {
	jwtSecret    []byte
	keyValidator KeyValidator
}

// NewMiddleware creates a new authentication middleware with the given JWT secret and key validator.
func NewMiddleware(jwtSecret string, kv KeyValidator) *Middleware {
	return &Middleware{
		jwtSecret:    []byte(jwtSecret),
		keyValidator: kv,
	}
}

// Authenticate is an HTTP middleware that validates Bearer tokens or API keys.
func (m *Middleware) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "missing authorization header", http.StatusUnauthorized)
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 {
			http.Error(w, "invalid authorization format", http.StatusUnauthorized)
			return
		}

		switch parts[0] {
		case "Bearer":
			claims, err := m.validateJWT(parts[1])
			if err != nil {
				http.Error(w, "invalid token", http.StatusUnauthorized)
				return
			}
			ctx := context.WithValue(r.Context(), UserContextKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))

		case "APIKey":
			valid, err := m.keyValidator.ValidateKey(r.Context(), parts[1])
			if err != nil || !valid {
				http.Error(w, "invalid api key", http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r)

		default:
			http.Error(w, "unsupported auth scheme", http.StatusUnauthorized)
		}
	})
}

func (m *Middleware) validateJWT(tokenStr string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return m.jwtSecret, nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token claims")
	}
	return claims, nil
}

// GenerateToken creates a signed JWT token for the given user with a 24-hour expiry.
func (m *Middleware) GenerateToken(userID, email, role string) (string, error) {
	claims := &Claims{
		UserID: userID,
		Email:  email,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(m.jwtSecret)
}
