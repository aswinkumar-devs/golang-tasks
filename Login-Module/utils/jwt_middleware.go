package utils

import (
	"context"
	"net/http"
	"strings"
	"time"

	"Login-Module/config"

	"github.com/golang-jwt/jwt/v5"
)

// custom context key (avoids collision)
type contextKey string

const userEmailKey contextKey = "email"

func JWTMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		// ===== 1. Get Authorization Header =====
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Missing Authorization header", http.StatusUnauthorized)
			return
		}

		// ===== 2. Validate Format =====
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			http.Error(w, "Invalid Authorization format", http.StatusUnauthorized)
			return
		}

		tokenStr := parts[1]

		// ===== 3. Parse Token (STRICT) =====
		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {

			//  Validate signing method
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrTokenSignatureInvalid
			}

			return []byte(config.GetEnv("JWT_SECRET")), nil
		})

		if err != nil {
			http.Error(w, "Token parsing error: "+err.Error(), http.StatusUnauthorized)
			return
		}

		if !token.Valid {
			http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
			return
		}

		// ===== 4. Extract Claims Safely =====
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			http.Error(w, "Invalid token claims", http.StatusUnauthorized)
			return
		}

		// ===== 5. Check Expiration =====
		if exp, ok := claims["exp"].(float64); ok {
			if int64(exp) < time.Now().Unix() {
				http.Error(w, "Token expired", http.StatusUnauthorized)
				return
			}
		}

		// ===== 6. Extract Email =====
		emailVal, ok := claims["email"]
		if !ok {
			http.Error(w, "Email not found in token", http.StatusUnauthorized)
			return
		}

		email, ok := emailVal.(string)
		if !ok {
			http.Error(w, "Invalid email type in token", http.StatusUnauthorized)
			return
		}

		// ===== 7. Add Email to Context =====
		ctx := context.WithValue(r.Context(), userEmailKey, email)

		// ===== 8. Continue Request =====
		next(w, r.WithContext(ctx))
	}
}
func GetEmailFromContext(r *http.Request) string {
	email, _ := r.Context().Value(userEmailKey).(string)
	return email
}