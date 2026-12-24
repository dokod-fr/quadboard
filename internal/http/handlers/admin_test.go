package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dokod-fr/quadboard/internal/app"
	"github.com/dokod-fr/quadboard/internal/auth"
	"github.com/dokod-fr/quadboard/internal/config"
	"github.com/dokod-fr/quadboard/internal/domain"
)

func TestDetailsAreForAdministrators(t *testing.T) {
	containers := []domain.Container{{Name: "wiki", Image: "wiki:secret-version"}}
	catalog := app.NewCatalog(app.NewProviderRegistry(staticProvider{
		{ID: "wiki", Name: "wiki", URL: "https://wiki", Kind: domain.KindApp, Source: "wiki.pod", Containers: containers},
		{ID: "vpn", Name: "vpn", Kind: domain.KindService, Source: "vpn.container", Containers: containers},
		{ID: "job", Name: "job", Kind: domain.KindTask, Source: "job.container", Containers: containers},
		{ID: "vault", Name: "vault", Group: "other", Kind: domain.KindApp, Source: "vault.pod", Containers: containers},
	}))
	if _, err := catalog.Refresh(); err != nil {
		t.Fatal(err)
	}
	oidc := config.AuthConfig{OIDC: &config.OIDCConfig{Issuer: "https://idp"}}

	tests := []struct {
		name       string
		auth       config.AuthConfig
		adminGroup string
		groups     []string
		admin      bool
	}{
		{"administrator", oidc, "admins", []string{"admins"}, true},
		{"user", oidc, "admins", []string{"users"}, false},
		{"no admin group", oidc, "", []string{"admins", ""}, false},
		{"without authentication", config.AuthConfig{}, "admins", nil, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{Auth: tt.auth, UI: config.UIConfig{AdminGroup: tt.adminGroup, DozzleURL: "https://dozzle/"}}
			serve := func(handler http.HandlerFunc) string {
				req := httptest.NewRequest(http.MethodGet, "/", nil)
				req = req.WithContext(auth.WithSession(req.Context(), auth.Session{Username: "bob", Groups: tt.groups}))
				rec := httptest.NewRecorder()
				handler(rec, req)
				return rec.Body.String()
			}

			body := serve(NewCatalogHandler(catalog, cfg).Serve)
			var views []ResourceView
			if err := json.Unmarshal([]byte(body), &views); err != nil {
				t.Fatal(err)
			}
			want := 2 // wiki, and vault even when restricted
			if tt.admin {
				want = 4
			}
			if len(views) != want {
				t.Errorf("Expected %d resources, got %+v", want, views)
			}
			if got := strings.Contains(body, "secret-version") && strings.Contains(body, "wiki.pod"); got != tt.admin {
				t.Errorf("details sent = %v, want %v: %s", got, tt.admin, body)
			}
			for _, v := range views {
				if v.ID == "vault" && !v.Authorized && (v.Source != "" || v.Containers != nil) {
					t.Errorf("restricted resource leaks details: %+v", v)
				}
			}

			var me struct {
				Admin     bool   `json:"admin"`
				DozzleURL string `json:"dozzleUrl"`
			}
			if err := json.Unmarshal([]byte(serve(NewMeHandler(cfg).Serve)), &me); err != nil {
				t.Fatal(err)
			}
			if me.Admin != tt.admin || (me.DozzleURL == "https://dozzle") != tt.admin {
				t.Errorf("unexpected /me: %+v", me)
			}
		})
	}
}
