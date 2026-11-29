package middleware

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/dokod-fr/quadboard/internal/auth"
)

func TestParseTrustedProxies(t *testing.T) {
	proxies, err := ParseTrustedProxies([]string{"10.0.0.2", " 192.168.1.0/24 ", "", "fd00::/8", "::ffff:172.16.0.1"})
	if err != nil {
		t.Fatalf("ParseTrustedProxies() unexpected error: %v", err)
	}
	if len(proxies) != 4 {
		t.Fatalf("Expected 4 prefixes, got %d: %v", len(proxies), proxies)
	}

	for _, invalid := range []string{"not-an-ip", "10.0.0.0/33", "10.0.0.1:80"} {
		if _, err := ParseTrustedProxies([]string{invalid}); err == nil {
			t.Errorf("ParseTrustedProxies(%q): expected an error, got nil", invalid)
		}
	}
}

func TestTrustedProxiesContains(t *testing.T) {
	proxies, err := ParseTrustedProxies([]string{"10.0.0.2", "192.168.1.0/24", "fd00::/8", "172.16.0.1"})
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		remoteAddr string
		want       bool
	}{
		{"10.0.0.2:51234", true},
		{"10.0.0.3:51234", false},
		{"192.168.1.42:80", true},
		{"192.168.2.1:80", false},
		{"[fd00::1]:443", true},
		{"[::ffff:172.16.0.1]:443", true}, // IPv4-mapped address on a dual-stack listener
		{"garbage", false},
	}
	for _, tt := range tests {
		if got := proxies.Contains(tt.remoteAddr); got != tt.want {
			t.Errorf("Contains(%q) = %v, want %v", tt.remoteAddr, got, tt.want)
		}
	}

	if (TrustedProxies{}).Contains("10.0.0.2:1") {
		t.Error("An empty list must trust nobody")
	}
}

func TestAuthMiddlewareIdentityHeaders(t *testing.T) {
	proxies, err := ParseTrustedProxies([]string{"10.0.0.2"})
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name       string
		proxies    TrustedProxies
		remoteAddr string
		wantStatus int
	}{
		{"trusted proxy", proxies, "10.0.0.2:40000", http.StatusOK},
		{"unknown proxy", proxies, "10.0.0.66:40000", http.StatusUnauthorized},
		{"empty list", nil, "10.0.0.2:40000", http.StatusUnauthorized},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got auth.Session
			var called bool
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
				got, _ = auth.SessionFromContext(r.Context())
			})

			req := httptest.NewRequest(http.MethodGet, "/api/v1/catalog", nil)
			req.RemoteAddr = tt.remoteAddr
			req.Header.Set("Remote-User", "mallory")
			req.Header.Set("Remote-Groups", "admins, users")
			rec := httptest.NewRecorder()

			// No OIDC instance: without trusted headers, the request must be rejected.
			AuthMiddleware(nil, tt.proxies)(next).ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("Expected status %d, got %d", tt.wantStatus, rec.Code)
			}
			if tt.wantStatus != http.StatusOK {
				if called {
					t.Fatal("Next handler must not be called for an untrusted request")
				}
				return
			}
			if got.Username != "mallory" || got.Source != "headers" {
				t.Errorf("Unexpected session: %+v", got)
			}
			if !slices.Equal(got.Groups, []string{"admins", "users"}) {
				t.Errorf("Unexpected groups: %v", got.Groups)
			}
		})
	}
}
