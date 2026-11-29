package middleware

import (
	"net/http"
	"strings"
)

// StaticAssetsMiddleware sets the cache policy of /assets/*. JS and CSS file
// names carry a content hash, so they can be cached for a year; other assets
// (logos, favicon) keep a fixed name and must be revalidated.
func StaticAssetsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/assets/js/") || strings.HasPrefix(r.URL.Path, "/assets/css/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		next.ServeHTTP(w, r)
	})
}
