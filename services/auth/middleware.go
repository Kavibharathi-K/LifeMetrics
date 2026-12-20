package auth

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const userIDKey contextKey = "user_id"

func AuthMiddleware(next http.Handler) http.Handler {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		authHeader := r.Header.Get("Authorization")

		if authHeader == "" {
			log.Printf("component=auth event=middleware_missing_authorization method=%s path=%s", r.Method, r.URL.Path)
			http.Error(w, "authorization header required", http.StatusUnauthorized)
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)

		if len(parts) != 2 || parts[0] != "Bearer" {
			log.Printf("component=auth event=middleware_invalid_authorization_header method=%s path=%s", r.Method, r.URL.Path)
			http.Error(w, "invalid authorization header", http.StatusUnauthorized)
			return
		}

		tokenString := parts[1]

		secret := os.Getenv("LIFEMETRICS_JWT_SECRET")

		if secret == "" {
			log.Printf("component=auth event=jwt_secret_missing method=%s path=%s", r.Method, r.URL.Path)
			http.Error(w, "authentication configuration error", http.StatusInternalServerError)
			return
		}

		token, err := jwt.Parse(
			tokenString,
			func(token *jwt.Token) (interface{}, error) {

				if token.Method != jwt.SigningMethodHS256 {
					return nil, errors.New("unexpected signing method")
				}

				return []byte(secret), nil
			},
			jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		)

		if err != nil || !token.Valid {
			log.Printf("component=auth event=jwt_validation_failed method=%s path=%s error=%q", r.Method, r.URL.Path, err)
			http.Error(w, "invalid or expired token", http.StatusUnauthorized)
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)

		if !ok {
			log.Printf("component=auth event=jwt_claims_invalid method=%s path=%s", r.Method, r.URL.Path)
			http.Error(w, "invalid token claims", http.StatusUnauthorized)
			return
		}

		userIDFloat, ok := claims["user_id"].(float64)

		if !ok {
			log.Printf("component=auth event=jwt_user_id_missing method=%s path=%s", r.Method, r.URL.Path)
			http.Error(w, "invalid user id in token", http.StatusUnauthorized)
			return
		}

		userID := int64(userIDFloat)

		ctx := context.WithValue(r.Context(), userIDKey, userID)
		log.Printf("component=auth event=request_authenticated method=%s path=%s user_id=%d", r.Method, r.URL.Path, userID)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func GetUserID(ctx context.Context) (int64, error) {

	userID, ok := ctx.Value(userIDKey).(int64)

	if !ok {
		return 0, errors.New("user id not found in context")
	}

	return userID, nil
}
