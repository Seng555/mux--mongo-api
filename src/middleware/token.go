package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"mux-mongo-api/src/configs"

	"github.com/golang-jwt/jwt/v4"
)

type contextKey string

const userContextKey contextKey = "auth"

type UserInfo struct {
	ID string `json:"id"`
}

// CheckToken rejects a request without a valid bearer token.
func CheckToken(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, err := extractToken(r)
		if err != nil {
			HandleUnauthorized(w, "missing or malformed authorization header")
			return
		}

		info, err := decodeJWT(token)
		if err != nil {
			HandleUnauthorized(w, "invalid or expired token")
			return
		}

		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userContextKey, info)))
	})
}

// UserFrom returns the caller stored on the request context.
func UserFrom(ctx context.Context) (*UserInfo, bool) {
	info, ok := ctx.Value(userContextKey).(*UserInfo)
	return info, ok
}

func extractToken(r *http.Request) (string, error) {
	header := r.Header.Get("Authorization")
	if header == "" {
		return "", errors.New("no token provided")
	}

	parts := strings.Fields(header)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return "", errors.New("authorization header must be Bearer <token>")
	}

	return parts[1], nil
}

func decodeJWT(tokenString string) (*UserInfo, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(configs.EnvPrivateKey()), nil
	})
	if err != nil || !token.Valid {
		return nil, errors.New("invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("invalid claims")
	}

	id, ok := claims["id"].(string)
	if !ok || id == "" {
		return nil, errors.New("token has no subject")
	}

	return &UserInfo{ID: id}, nil
}
