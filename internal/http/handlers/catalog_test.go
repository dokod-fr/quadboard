package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dokod-fr/quadboard/internal/app"
	"github.com/dokod-fr/quadboard/internal/auth"
	"github.com/dokod-fr/quadboard/internal/config"
	"github.com/dokod-fr/quadboard/internal/domain"
)

type staticProvider []domain.Resource

func (p staticProvider) Resources() ([]domain.Resource, error) { return p, nil }

func newTestCatalog(t *testing.T) *app.Catalog {
	t.Helper()
	catalog := app.NewCatalog(app.NewProviderRegistry(staticProvider{
		{ID: "grafana", Name: "grafana", Group: "admins", URL: "https://grafana.internal", Description: "Metrics", Logo: "logo.svg", Tags: []string{"monitoring"}},
		{ID: "wiki", Name: "wiki", Group: "users", URL: "https://wiki.internal", Description: "Docs"},
		{ID: "public", Name: "public", URL: "https://public.internal"},
	}))
	if _, err := catalog.Refresh(); err != nil {
		t.Fatal(err)
	}
	return catalog
}

func serveCatalog(t *testing.T, cfg *config.Config, session *auth.Session) map[string]ResourceView {
	t.Helper()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/catalog", nil)
	if session != nil {
		req = req.WithContext(auth.WithSession(req.Context(), *session))
	}
	rec := httptest.NewRecorder()

	NewCatalogHandler(newTestCatalog(t), cfg).Serve(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d", rec.Code)
	}

	var views []ResourceView
	if err := json.NewDecoder(rec.Body).Decode(&views); err != nil {
		t.Fatalf("Invalid JSON: %v", err)
	}

	byName := make(map[string]ResourceView, len(views))
	for _, v := range views {
		byName[v.Name] = v
	}
	return byName
}

func TestCatalogHidesUnauthorizedDetails(t *testing.T) {
	cfg := &config.Config{Auth: config.AuthConfig{OIDC: &config.OIDCConfig{Issuer: "https://idp"}}}
	views := serveCatalog(t, cfg, &auth.Session{Username: "bob", Groups: []string{"users"}})

	if len(views) != 3 {
		t.Fatalf("Expected 3 resources, got %d", len(views))
	}

	restricted := views["grafana"]
	if restricted.Authorized {
		t.Fatal("grafana must not be authorized for group users")
	}
	if restricted.URL != "" || restricted.Description != "" || restricted.Logo != "" || restricted.Tags != nil {
		t.Errorf("Unauthorized resource leaks details: %+v", restricted)
	}
	if restricted.Group != "admins" || restricted.DisplayName != "admins" {
		t.Errorf("Unauthorized resource must keep its group, got %+v", restricted)
	}

	for _, name := range []string{"wiki", "public"} {
		v := views[name]
		if !v.Authorized || v.URL == "" {
			t.Errorf("%s must be authorized with its URL, got %+v", name, v)
		}
	}
}

func TestCatalogHideUnauthorizedGroups(t *testing.T) {
	cfg := &config.Config{
		Auth: config.AuthConfig{OIDC: &config.OIDCConfig{Issuer: "https://idp"}},
		UI:   config.UIConfig{HideUnauthorizedGroups: true},
	}
	views := serveCatalog(t, cfg, &auth.Session{Username: "bob", Groups: []string{"users"}})

	if _, ok := views["grafana"]; ok {
		t.Error("grafana must be hidden")
	}
	if len(views) != 2 {
		t.Errorf("Expected 2 resources, got %d", len(views))
	}
}

func TestCatalogWithoutAuth(t *testing.T) {
	views := serveCatalog(t, &config.Config{}, nil)

	for name, v := range views {
		if !v.Authorized || v.URL == "" {
			t.Errorf("%s must be fully visible without authentication, got %+v", name, v)
		}
	}
}
