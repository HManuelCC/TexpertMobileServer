package midelware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type JWTAuth struct {
	PublicKey interface{} // *rsa.PublicKey normalmente
}

type ctxKey string

const UserIDKey ctxKey = "userID"

func (a *JWTAuth) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		// ===== 1. Obtener el header =====
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "missing Authorization header", http.StatusUnauthorized)
			return
		}

		// ===== 2. Debe venir como: Bearer <token> =====
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			http.Error(w, "invalid Authorization format", http.StatusUnauthorized)
			return
		}
		tokenString := parts[1]

		// ===== 3. Parse + Validación =====
		token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {

			// Forzar RS256
			if _, ok := t.Method.(*jwt.SigningMethodRSA); !ok {
				return nil, errors.New("unexpected signing method")
			}

			return a.PublicKey, nil
		})

		if err != nil {
			http.Error(w, "invalid token: "+err.Error(), http.StatusUnauthorized)
			return
		}

		if !token.Valid {
			http.Error(w, "token not valid", http.StatusUnauthorized)
			return
		}

		// ===== 4. Guardar datos del usuario en el contexto =====
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			http.Error(w, "invalid claims", http.StatusUnauthorized)
			return
		}

		ctx := r.Context()
		ctx = context.WithValue(ctx, UserIDKey, claims["sub"])

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
