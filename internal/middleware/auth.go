package middleware

import (
	"net/http"
	"strings"
)

const AuthToken = "secret-goprobe-token"

func Auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("Authorization")
		if token == "" {
			token = r.URL.Query().Get("token")
		}
		
		token = strings.TrimPrefix(token, "Bearer ")

		if token != AuthToken {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		next(w, r)
	}
}
