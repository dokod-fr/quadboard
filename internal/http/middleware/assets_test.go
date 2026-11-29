package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestStaticAssetsCachePolicy(t *testing.T) {
	handler := StaticAssetsMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))

	tests := map[string]string{
		// Hashed names: safe to keep for a year.
		"/assets/js/app-DsCC4eIw.js":         "public, max-age=31536000, immutable",
		"/assets/js/chunks/save-CiUfL2DY.js": "public, max-age=31536000, immutable",
		"/assets/css/index-DPKvucOt.css":     "public, max-age=31536000, immutable",
		// Fixed names: must be revalidated.
		"/assets/img/quadboard-color.svg": "no-cache",
	}

	for path, want := range tests {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if got := rec.Header().Get("Cache-Control"); got != want {
			t.Errorf("%s: Cache-Control = %q, want %q", path, got, want)
		}
	}
}
