package app

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dokod-fr/quadboard/internal/domain"
)

type fixedProvider []domain.Resource

func (p fixedProvider) Resources() ([]domain.Resource, error) { return p, nil }

func newMonitoredCatalog(t *testing.T, resources ...domain.Resource) (*Catalog, *Monitor) {
	t.Helper()
	catalog := NewCatalog(NewProviderRegistry(fixedProvider(resources)))
	if _, err := catalog.Refresh(); err != nil {
		t.Fatal(err)
	}
	return catalog, NewMonitor(catalog)
}

func healthOf(catalog *Catalog, id string) domain.HealthStatus {
	for _, r := range catalog.Resources() {
		if r.ID == id {
			return r.Health
		}
	}
	return ""
}

func app(id, url string, networks ...string) domain.Resource {
	return domain.Resource{
		ID: id, Kind: domain.KindApp, Health: domain.HealthUnknown,
		Endpoint: &domain.Endpoint{URL: url, Networks: networks},
	}
}

// closedURL is the address of a server that has just stopped.
func closedURL() string {
	server := httptest.NewServer(http.NotFoundHandler())
	server.Close()
	return server.URL
}

func TestMonitorStatuses(t *testing.T) {
	serve := func(status int) string {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Location", "http://unreachable.invalid/")
			w.WriteHeader(status)
		}))
		t.Cleanup(server.Close)
		return server.URL
	}
	secure := httptest.NewTLSServer(http.NotFoundHandler())
	t.Cleanup(secure.Close)

	// Accepts connections but does not speak HTTP.
	raw, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = raw.Close() })
	go func() {
		for {
			conn, err := raw.Accept()
			if err != nil {
				return
			}
			_, _ = conn.Write([]byte("not http\n"))
			_ = conn.Close()
		}
	}()

	want := map[string]domain.HealthStatus{
		"ok":           domain.HealthHealthy,
		"redirect":     domain.HealthHealthy,
		"unauthorized": domain.HealthHealthy,
		"tls":          domain.HealthHealthy,
		"not-http":     domain.HealthHealthy,
		"bad-gateway":  domain.HealthUnreachable,
		"refused":      domain.HealthUnreachable,
		"no-endpoint":  domain.HealthUnknown,
	}
	catalog, monitor := newMonitoredCatalog(t,
		app("ok", serve(200)), app("redirect", serve(302)), app("unauthorized", serve(401)),
		app("tls", secure.URL), app("not-http", "http://"+raw.Addr().String()),
		app("bad-gateway", serve(502)), app("refused", closedURL()),
		domain.Resource{ID: "no-endpoint", Kind: domain.KindApp, Health: domain.HealthUnknown},
	)
	version := catalog.Status().Version
	for range failuresBeforeUnreachable {
		monitor.Check(context.Background())
	}

	for id, status := range want {
		if got := healthOf(catalog, id); got != status {
			t.Errorf("%s: health = %q, want %q", id, got, status)
		}
	}

	// Health is not a change of the catalog, and survives a scan.
	diff, err := catalog.Refresh()
	if err != nil {
		t.Fatal(err)
	}
	if !diff.Empty() || catalog.Status().Version != version {
		t.Errorf("health must not change the catalog: %+v", diff)
	}
	if got := healthOf(catalog, "refused"); got != domain.HealthUnreachable {
		t.Errorf("health lost by the scan: %q", got)
	}
}

func TestMonitorToleratesOneFailure(t *testing.T) {
	status := http.StatusOK
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(status) }))
	defer server.Close()
	catalog, monitor := newMonitoredCatalog(t, app("app", server.URL))

	for i, step := range []struct {
		status int
		want   domain.HealthStatus
	}{
		{200, domain.HealthHealthy},
		{503, domain.HealthHealthy},
		{503, domain.HealthUnreachable},
		{200, domain.HealthHealthy},
		{503, domain.HealthHealthy},
	} {
		status = step.status
		monitor.Check(context.Background())
		if got := healthOf(catalog, "app"); got != step.want {
			t.Errorf("step %d: health = %q, want %q", i, got, step.want)
		}
	}
}

func TestMonitorUnresolvedNames(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()

	// .invalid never resolves (RFC 2606).
	catalog, monitor := newMonitoredCatalog(t,
		app("up", server.URL, "shared"),
		app("stopped", "http://stopped.invalid/", "shared"),
		app("elsewhere", "http://elsewhere.invalid/", "other"),
	)
	for range failuresBeforeUnreachable {
		monitor.Check(context.Background())
	}

	if got := healthOf(catalog, "stopped"); got != domain.HealthUnreachable {
		t.Errorf("stopped container on a visible network: %q", got)
	}
	if got := healthOf(catalog, "elsewhere"); got != domain.HealthUnknown {
		t.Errorf("container on a network QuadBoard cannot see: %q", got)
	}
}

func TestMonitorIgnoresInterruptedChecks(t *testing.T) {
	catalog, monitor := newMonitoredCatalog(t, app("app", closedURL()))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for range failuresBeforeUnreachable {
		monitor.Check(ctx)
	}
	if got := healthOf(catalog, "app"); got != domain.HealthUnknown {
		t.Errorf("health = %q, want unknown", got)
	}
}
