package quadlet

import (
	"github.com/dokod-fr/quadboard/internal/domain"
)

type Provider struct {
	paths []string
	logos LogoResolver
}

// New creates a Quadlet provider scanning paths. logos guesses the logo of
// resources without icon nor logo; nil disables it.
func New(logos LogoResolver, paths ...string) *Provider {
	return &Provider{
		paths: paths,
		logos: logos,
	}
}

func (p *Provider) Resources() ([]domain.Resource, error) {
	model, err := Load(p.paths...)
	if err != nil {
		return nil, err
	}

	if err := Parse(model); err != nil {
		return nil, err
	}

	return Build(model, p.logos)
}
