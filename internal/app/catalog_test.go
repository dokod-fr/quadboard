package app_test

import (
	"context"
	"errors"
	"slices"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/dokod-fr/quadboard/internal/app"
	"github.com/dokod-fr/quadboard/internal/domain"
)

type MockProvider struct {
	mockResources []domain.Resource
}

func (m *MockProvider) Resources() ([]domain.Resource, error) {
	return m.mockResources, nil
}

func TestCatalog_RefreshAndResources(t *testing.T) {
	mockResource := domain.Resource{ /* configure un mock minimaliste ici */ }
	provider := &MockProvider{mockResources: []domain.Resource{mockResource}}

	registry := app.NewProviderRegistry(provider)
	catalog := app.NewCatalog(registry)

	// Clean up the catalog
	if len(catalog.Resources()) != 0 {
		t.Fatal("Catalog should be empty at initial state")
	}

	_, err := catalog.Refresh()
	if err != nil {
		t.Fatalf("Refresh failed: %v", err)
	}

	res := catalog.Resources()
	if len(res) != 1 {
		t.Fatalf("Expected 1 resource got %d", len(res))
	}
}

type failingProvider struct{}

func (failingProvider) Resources() ([]domain.Resource, error) {
	return nil, errors.New("boom")
}

func TestRegistry_FailingProviderDoesNotHideOthers(t *testing.T) {
	ok := &MockProvider{mockResources: []domain.Resource{{ID: "a"}, {ID: "b"}}}

	resources, err := app.NewProviderRegistry(failingProvider{}, ok).Resources()
	if err != nil {
		t.Fatalf("Expected no error when one provider still works, got %v", err)
	}
	if len(resources) != 2 {
		t.Fatalf("Expected the 2 resources of the working provider, got %d", len(resources))
	}
}

func TestRegistry_AllProvidersFail(t *testing.T) {
	if _, err := app.NewProviderRegistry(failingProvider{}, failingProvider{}).Resources(); err == nil {
		t.Fatal("Expected an error when every provider fails")
	}
}

// switchableProvider returns whatever the test sets, or an error.
type switchableProvider struct {
	mu        sync.Mutex
	resources []domain.Resource
	err       error
}

func (p *switchableProvider) set(resources []domain.Resource, err error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.resources, p.err = resources, err
}

func (p *switchableProvider) Resources() ([]domain.Resource, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.resources, p.err
}

func ids(resources []domain.Resource) []string {
	out := make([]string, 0, len(resources))
	for _, r := range resources {
		out = append(out, r.ID)
	}
	sort.Strings(out)
	return out
}

func TestCatalog_RefreshDiff(t *testing.T) {
	provider := &switchableProvider{}
	catalog := app.NewCatalog(app.NewProviderRegistry(provider))

	if s := catalog.Status(); s.Version != 0 || !s.ScannedAt.IsZero() {
		t.Fatalf("Expected an empty status before the first scan, got %+v", s)
	}

	// First scan: everything is added.
	provider.set([]domain.Resource{{ID: "a", URL: "https://a"}, {ID: "b"}, {ID: "c"}}, nil)
	diff, err := catalog.Refresh()
	if err != nil {
		t.Fatal(err)
	}
	if got := ids(diff.Added); !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Errorf("Added = %v", got)
	}
	first := catalog.Status()
	if first.Version != 1 || first.ScannedAt.IsZero() {
		t.Errorf("Expected version 1 with a scan date, got %+v", first)
	}

	// a modified, b removed, d added, c unchanged.
	provider.set([]domain.Resource{{ID: "a", URL: "https://a2"}, {ID: "c"}, {ID: "d"}}, nil)
	diff, err = catalog.Refresh()
	if err != nil {
		t.Fatal(err)
	}
	if got := ids(diff.Added); !slices.Equal(got, []string{"d"}) {
		t.Errorf("Added = %v", got)
	}
	if got := ids(diff.Updated); !slices.Equal(got, []string{"a"}) {
		t.Errorf("Updated = %v", got)
	}
	if got := ids(diff.Removed); !slices.Equal(got, []string{"b"}) {
		t.Errorf("Removed = %v", got)
	}
	if catalog.Status().Version != 2 {
		t.Errorf("Expected version 2, got %d", catalog.Status().Version)
	}

	// Nothing changed: same version, newer scan date.
	before := catalog.Status()
	diff, err = catalog.Refresh()
	if err != nil {
		t.Fatal(err)
	}
	after := catalog.Status()
	if !diff.Empty() || after.Version != before.Version || after.ScannedAt.Before(before.ScannedAt) {
		t.Errorf("Unchanged scan: diff %+v, status %+v -> %+v", diff, before, after)
	}
}

func TestCatalog_RefreshErrorKeepsPreviousCatalog(t *testing.T) {
	provider := &switchableProvider{}
	catalog := app.NewCatalog(app.NewProviderRegistry(provider))

	provider.set([]domain.Resource{{ID: "a"}}, nil)
	if _, err := catalog.Refresh(); err != nil {
		t.Fatal(err)
	}
	status := catalog.Status()

	provider.set(nil, errors.New("disk on fire"))
	if _, err := catalog.Refresh(); err == nil {
		t.Fatal("Expected the provider error")
	}

	if got := ids(catalog.Resources()); !slices.Equal(got, []string{"a"}) {
		t.Errorf("Previous resources must be kept, got %v", got)
	}
	if catalog.Status() != status {
		t.Errorf("Status must not change on error: %+v -> %+v", status, catalog.Status())
	}
}

func TestCatalog_ConcurrentRefresh(t *testing.T) {
	provider := &switchableProvider{}
	provider.set([]domain.Resource{{ID: "a"}, {ID: "b"}}, nil)
	catalog := app.NewCatalog(app.NewProviderRegistry(provider))

	var wg sync.WaitGroup
	var added sync.Map
	for i := range 20 {
		wg.Add(2)
		go func() {
			defer wg.Done()
			diff, err := catalog.Refresh()
			if err != nil {
				t.Error(err)
			}
			for _, r := range diff.Added {
				if _, dup := added.LoadOrStore(r.ID, i); dup {
					t.Errorf("%s reported as added twice: scans must not overlap", r.ID)
				}
			}
		}()
		go func() {
			defer wg.Done()
			_ = catalog.Resources()
			_ = catalog.Status()
		}()
	}
	wg.Wait()

	if catalog.Status().Version != 1 {
		t.Errorf("Expected a single change, got version %d", catalog.Status().Version)
	}
}

func TestCatalog_WatchPicksUpChangesAndStops(t *testing.T) {
	provider := &switchableProvider{}
	provider.set([]domain.Resource{{ID: "a"}}, nil)
	catalog := app.NewCatalog(app.NewProviderRegistry(provider))
	if _, err := catalog.Refresh(); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		catalog.Watch(ctx, 10*time.Millisecond)
		close(done)
	}()

	provider.set([]domain.Resource{{ID: "a"}, {ID: "b"}}, nil)

	deadline := time.After(2 * time.Second)
	for len(catalog.Resources()) != 2 {
		select {
		case <-deadline:
			t.Fatal("The added resource was not picked up by the periodic scan")
		case <-time.After(5 * time.Millisecond):
		}
	}

	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Watch did not return after cancellation")
	}
}
