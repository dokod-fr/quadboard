package http

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dokod-fr/quadboard/internal/app"
	"github.com/dokod-fr/quadboard/internal/auth"
	"github.com/dokod-fr/quadboard/internal/config"
	"github.com/dokod-fr/quadboard/internal/http/middleware"
)

func TestRouterRefreshRoute(t *testing.T) {
	newCatalog := func() *app.Catalog { return app.NewCatalog(app.NewProviderRegistry()) }

	trusted, err := middleware.ParseTrustedProxies([]string{"10.0.0.2"})
	if err != nil {
		t.Fatal(err)
	}
	withOIDC := &config.Config{Auth: config.AuthConfig{OIDC: &config.OIDCConfig{Issuer: "https://idp"}}}

	tests := []struct {
		name       string
		oidc       *auth.OIDC
		cfg        *config.Config
		fromProxy  bool
		wantStatus int
	}{
		{"without OIDC: public", nil, &config.Config{}, false, http.StatusOK},
		// The zero OIDC value is enough: without a session cookie, the middleware redirects to /login.
		{"with OIDC, not logged in", &auth.OIDC{}, withOIDC, false, http.StatusFound},
		{"with OIDC, trusted proxy headers", &auth.OIDC{}, withOIDC, true, http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := NewRouter(newCatalog(), tt.oidc, trusted, tt.cfg)

			req := httptest.NewRequest(http.MethodPost, "/api/v1/catalog/refresh", nil)
			if tt.fromProxy {
				req.RemoteAddr = "10.0.0.2:40000"
				req.Header.Set("Remote-User", "alice")
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("Expected %d, got %d", tt.wantStatus, rec.Code)
			}
		})
	}

	// GET on the refresh route is not allowed.
	rec := httptest.NewRecorder()
	NewRouter(newCatalog(), nil, nil, &config.Config{}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/catalog/refresh", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET: expected 405, got %d", rec.Code)
	}
}
