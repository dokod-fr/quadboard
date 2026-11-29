package app_test

import (
	"errors"
	"testing"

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

	err := catalog.Refresh()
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
