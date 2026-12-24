package quadlet

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"testing"
)

// fakeResolver knows a fixed set of logos and counts the lookups per name.
type fakeResolver struct {
	known map[string]bool

	mu    sync.Mutex
	calls map[string]int
}

func (f *fakeResolver) Resolve(_ context.Context, name string) (string, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.calls == nil {
		f.calls = make(map[string]int)
	}
	f.calls[name]++
	return "https://logos.test/" + name, f.known[name]
}

func TestLogoName(t *testing.T) {
	tests := map[string]string{
		"docker.io/library/nextcloud:34.0.0-fpm-alpine": "nextcloud",
		"docker.io/vaultwarden/server:latest":           "vaultwarden",
		"docker.io/Amir20/Dozzle":                       "dozzle",
		"":                                              "",
	}
	for image, want := range tests {
		if got := logoName(image); got != want {
			t.Errorf("logoName(%q) = %q, want %q", image, got, want)
		}
	}
}

func TestBuildGuessesLogos(t *testing.T) {
	model, err := Load(filepath.Join("testdata", "registry"))
	if err != nil {
		t.Fatal(err)
	}
	if err := Parse(model); err != nil {
		t.Fatal(err)
	}

	// Testdata images: dozzle (has quadboard.icon), traefik, lldap,
	// and nextcloud then nginx in the nextcloud pod.
	logos := &fakeResolver{known: map[string]bool{"dozzle": true, "traefik": true, "nextcloud": true, "nginx": true}}
	resources, err := Build(model, logos)
	if err != nil {
		t.Fatal(err)
	}

	byID := make(map[string]string)
	for _, r := range resources {
		byID[r.ID] = r.Logo
	}

	if got := byID["traefik"]; got != "https://logos.test/traefik" {
		t.Errorf("traefik logo = %q", got)
	}
	if got := byID["dozzle"]; got != "" || logos.calls["dozzle"] != 0 {
		t.Errorf("dozzle has an icon: no lookup expected, got logo %q and %d calls", got, logos.calls["dozzle"])
	}
	if got := byID["lldap"]; got != "" {
		t.Errorf("lldap has no known logo, got %q", got)
	}
	// The pod gets the logo of the first of its containers that has one.
	if got := byID["nextcloud"]; got != "https://logos.test/nextcloud" {
		t.Errorf("nextcloud pod logo = %q", got)
	}

	for name, n := range logos.calls {
		if n != 1 {
			t.Errorf("resolver called %d times for %q, want 1", n, name)
		}
	}
}

func TestBuildSkipsResolverWhenIconSet(t *testing.T) {
	model, err := Load(filepath.Join("testdata", "naming"))
	if err != nil {
		t.Fatal(err)
	}
	if err := Parse(model); err != nil {
		t.Fatal(err)
	}

	// Every resource of this testdata sets quadboard.icon.
	logos := &fakeResolver{known: map[string]bool{"whoami": true, "it-tools": true, "jellyfin": true}}
	if _, err := Build(model, logos); err != nil {
		t.Fatal(err)
	}
	if len(logos.calls) != 0 {
		t.Errorf("resolver must not be called when an icon is set, got %v", logos.calls)
	}
}

func TestSimpleIconsResolver(t *testing.T) {
	var mu sync.Mutex
	hits := map[string]int{}
	status := map[string]int{"/nextcloud": http.StatusOK, "/unknown": http.StatusNotFound, "/flaky": http.StatusBadGateway}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits[r.URL.Path]++
		mu.Unlock()
		if r.Method != http.MethodHead {
			t.Errorf("expected HEAD, got %s", r.Method)
		}
		w.WriteHeader(status[r.URL.Path])
	}))
	defer server.Close()

	resolver := newSimpleIconsResolver(server.URL)
	ctx := context.Background()

	for range 2 {
		if url, ok := resolver.Resolve(ctx, "nextcloud"); !ok || url != server.URL+"/nextcloud" {
			t.Errorf("nextcloud: got %q, %v", url, ok)
		}
		if _, ok := resolver.Resolve(ctx, "unknown"); ok {
			t.Error("unknown: expected no logo")
		}
		if _, ok := resolver.Resolve(ctx, "flaky"); ok {
			t.Error("flaky: expected no logo on server error")
		}
	}

	mu.Lock()
	defer mu.Unlock()
	// Definitive answers are cached, server errors are retried.
	if hits["/nextcloud"] != 1 || hits["/unknown"] != 1 {
		t.Errorf("found / not found must be cached, got %v", hits)
	}
	if hits["/flaky"] != 2 {
		t.Errorf("server errors must not be cached, got %v", hits)
	}
}

func TestSimpleIconsResolverNetworkErrorNotCached(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	url := server.URL
	server.Close() // Connections are now refused.

	resolver := newSimpleIconsResolver(url)
	if _, ok := resolver.Resolve(context.Background(), "nextcloud"); ok {
		t.Fatal("expected no logo when the CDN is unreachable")
	}

	resolver.mu.Lock()
	defer resolver.mu.Unlock()
	if _, cached := resolver.cache["nextcloud"]; cached {
		t.Error("a network error must not be cached")
	}
}

func TestSimpleIconsResolverUsesKnownSlugs(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/traefikproxy" {
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	url, ok := newSimpleIconsResolver(server.URL).Resolve(context.Background(), "traefik")
	if want := server.URL + "/traefikproxy"; !ok || url != want {
		t.Errorf("Resolve(traefik) = %q, %v, want %q", url, ok, want)
	}
}
