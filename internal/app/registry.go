package app

import (
	"errors"
	"fmt"
	"log/slog"

	"github.com/dokod-fr/quadboard/internal/domain"
)

type ProviderRegistry struct {
	providers []domain.Provider
}

func NewProviderRegistry(providers ...domain.Provider) *ProviderRegistry {
	return &ProviderRegistry{
		providers: providers,
	}
}

// Resources aggregates the resources of every provider. A failing provider is
// logged and skipped so that it does not hide the others; an error is returned
// only when every provider failed.
func (s *ProviderRegistry) Resources() ([]domain.Resource, error) {
	var resources []domain.Resource
	var errs []error

	for _, provider := range s.providers {
		r, err := provider.Resources()
		if err != nil {
			slog.Error("Provider failed, its resources are skipped",
				slog.String("provider", fmt.Sprintf("%T", provider)),
				slog.Any("error", err),
			)
			errs = append(errs, err)
			continue
		}

		resources = append(resources, r...)
	}

	if len(s.providers) > 0 && len(errs) == len(s.providers) {
		return nil, errors.Join(errs...)
	}

	return resources, nil
}
