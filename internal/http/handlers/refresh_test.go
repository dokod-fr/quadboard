package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/dokod-fr/quadboard/internal/app"
	"github.com/dokod-fr/quadboard/internal/auth"
	"github.com/dokod-fr/quadboard/internal/config"
	"github.com/dokod-fr/quadboard/internal/domain"
)

type mutableProvider struct {
	mu        sync.Mutex
	resources []domain.Resource
}

func (p *mutableProvider) set(r []domain.Resource) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.resources = r
}

func (p *mutableProvider) Resources() ([]domain.Resource, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.resources, nil
}

func postRefresh(t *testing.T, h *RefreshHandler, session *auth.Session) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/catalog/refresh", nil)
	if session != nil {
		req = req.WithContext(auth.WithSession(req.Context(), *session))
	}
	rec := httptest.NewRecorder()
	h.Serve(rec, req)
	return rec
}

// catalogWithPendingChanges returns a scanned catalog whose next scan finds:
// notes added (users), secret added (admins), grafana updated (admins), vault removed (admins).
func catalogWithPendingChanges(t *testing.T) *app.Catalog {
	t.Helper()
	provider := &mutableProvider{}
	provider.set([]domain.Resource{
		{ID: "wiki", Name: "wiki", Group: "users"},
		{ID: "grafana", Name: "grafana", Group: "admins", URL: "https://grafana"},
		{ID: "vault", Name: "vault", Group: "admins"},
	})
	catalog := app.NewCatalog(app.NewProviderRegistry(provider))
	if _, err := catalog.Refresh(); err != nil {
		t.Fatal(err)
	}

	provider.set([]domain.Resource{
		{ID: "wiki", Name: "wiki", Group: "users"},
		{ID: "grafana", Name: "grafana", Group: "admins", URL: "https://grafana-v2"},
		{ID: "notes", Name: "notes", Group: "users"},
		{ID: "secret", Name: "secret", Group: "admins"},
	})
	return catalog
}

func TestRefreshCountsOnlyWhatTheUserSees(t *testing.T) {
	bob := &auth.Session{Username: "bob", Groups: []string{"users"}}
	oidc := config.AuthConfig{OIDC: &config.OIDCConfig{Issuer: "https://idp"}}

	tests := []struct {
		name string
		ui   config.UIConfig
		want RefreshResult
	}{
		// Restricted resources are listed greyed out: their arrival and removal
		// are visible, their updates are not.
		{"greyed out", config.UIConfig{}, RefreshResult{Added: 2, Updated: 0, Removed: 1}},
		// Hidden: nothing about admin resources may leak.
		{"hidden", config.UIConfig{HideUnauthorizedGroups: true}, RefreshResult{Added: 1, Updated: 0, Removed: 0}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			catalog := catalogWithPendingChanges(t)
			cfg := &config.Config{Auth: oidc, UI: tt.ui}
			h := NewRefreshHandler(catalog, NewCatalogHandler(catalog, cfg), time.Minute)

			rec := postRefresh(t, h, bob)
			if rec.Code != http.StatusOK {
				t.Fatalf("Expected 200, got %d", rec.Code)
			}

			var got RefreshResult
			if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
				t.Fatal(err)
			}
			if got.Added != tt.want.Added || got.Updated != tt.want.Updated || got.Removed != tt.want.Removed {
				t.Errorf("Expected %+v, got %+v", tt.want, got)
			}
			if got.Version != 2 || got.ScannedAt.IsZero() {
				t.Errorf("Expected version 2 with a scan date, got %+v", got)
			}
		})
	}
}

func TestRefreshCooldown(t *testing.T) {
	catalog := app.NewCatalog(app.NewProviderRegistry(&mutableProvider{}))
	h := NewRefreshHandler(catalog, NewCatalogHandler(catalog, &config.Config{}), time.Minute)

	if rec := postRefresh(t, h, nil); rec.Code != http.StatusOK {
		t.Fatalf("First refresh: expected 200, got %d", rec.Code)
	}

	rec := postRefresh(t, h, nil)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("Second refresh: expected 429, got %d", rec.Code)
	}
	if rec.Header().Get("Retry-After") != "60" {
		t.Errorf("Expected Retry-After: 60, got %q", rec.Header().Get("Retry-After"))
	}
}
