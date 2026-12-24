package auth

import (
	"context"
	"net/http"
	"strings"

	"github.com/ledgerflow/shared-go/pkg/httpx"
)

type contextKey string

const tenantKey contextKey = "tenant_id"

type Verifier interface {
	VerifyAPIKey(ctx context.Context, rawKey string) (tenantID string, err error)
}

func TenantID(ctx context.Context) string {
	v, _ := ctx.Value(tenantKey).(string)
	return v
}

func Middleware(v Verifier, publicPaths ...string) func(http.Handler) http.Handler {
	open := make(map[string]bool, len(publicPaths))
	for _, p := range publicPaths {
		open[p] = true
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if open[r.URL.Path] {
				next.ServeHTTP(w, r)
				return
			}
			key := strings.TrimSpace(r.Header.Get("X-API-Key"))
			if key == "" {
				httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "api key required")
				return
			}
			tenantID, err := v.VerifyAPIKey(r.Context(), key)
			if err != nil || tenantID == "" {
				httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "invalid api key")
				return
			}
			ctx := context.WithValue(r.Context(), tenantKey, tenantID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
