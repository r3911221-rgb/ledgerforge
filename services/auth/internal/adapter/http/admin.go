package httpadapter

import (
	"net/http"
	"strings"
)

func AdminOnly(adminKey string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health" || r.URL.Path == "/auth/verify" {
			next.ServeHTTP(w, r)
			return
		}
		got := strings.TrimSpace(r.Header.Get("X-Admin-Key"))
		if adminKey == "" || got != adminKey {
			writeJSON(w, http.StatusUnauthorized, map[string]any{
				"error": map[string]string{"code": "unauthorized", "message": "admin key required"},
			})
			return
		}
		next.ServeHTTP(w, r)
	})
}
