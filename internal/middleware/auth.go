package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"soccer-manager/internal/httputil"
	"soccer-manager/internal/i18n"
)

type userIDContextKey struct{}

// AuthMiddleware validates JWT Bearer tokens on protected routes.
type AuthMiddleware struct {
	jwtSecret []byte
}

// NewAuthMiddleware creates an AuthMiddleware with the given signing secret.
func NewAuthMiddleware(secret string) *AuthMiddleware {
	return &AuthMiddleware{jwtSecret: []byte(secret)}
}

// Wrap returns a new handler that runs JWT validation before calling next.
// If the token is absent or invalid it responds 401 and stops the chain.
func (m *AuthMiddleware) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lang := GetLang(r)

		raw, err := extractBearerToken(r)
		if err != nil || raw == "" {
			httputil.WriteError(w, http.StatusUnauthorized, i18n.T(lang, "error.unauthorized"))
			return
		}

		userID, err := m.parseToken(raw)
		if err != nil {
			httputil.WriteError(w, http.StatusUnauthorized, i18n.T(lang, "error.unauthorized"))
			return
		}

		ctx := context.WithValue(r.Context(), userIDContextKey{}, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// GetUserID retrieves the authenticated user's ID from the request context.
// Returns ("", false) when the middleware was not applied to this route.
func GetUserID(r *http.Request) (string, bool) {
	id, ok := r.Context().Value(userIDContextKey{}).(string)
	return id, ok
}

// extractBearerToken pulls the token string from "Authorization: Bearer <token>".
func extractBearerToken(r *http.Request) (string, error) {
	header := r.Header.Get("Authorization")
	if header == "" {
		return "", nil
	}
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
		return "", fmt.Errorf("malformed authorization header")
	}
	return strings.TrimSpace(parts[1]), nil
}

// parseToken validates the token and returns the subject (user ID).
func (m *AuthMiddleware) parseToken(tokenStr string) (string, error) {
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return m.jwtSecret, nil
	})
	if err != nil || !token.Valid {
		return "", fmt.Errorf("invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", fmt.Errorf("invalid claims")
	}

	sub, ok := claims["sub"].(string)
	if !ok || sub == "" {
		return "", fmt.Errorf("missing subject claim")
	}
	return sub, nil
}
