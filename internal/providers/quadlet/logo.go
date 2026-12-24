package quadlet

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

// LogoResolver finds a logo URL for an application name, e.g. "nextcloud".
// ok is false when no logo is known for this name.
type LogoResolver interface {
	Resolve(ctx context.Context, name string) (url string, ok bool)
}

// maxConcurrentLogoLookups bounds the parallel requests made during one scan.
const maxConcurrentLogoLookups = 8

// SimpleIconsResolver looks logos up on cdn.simpleicons.org with a HEAD request.
// Only definitive answers (found / not found) are cached: a network error or a
// server error is retried on the next scan instead of hiding the logo until restart.
type SimpleIconsResolver struct {
	baseURL string
	client  *http.Client

	mu    sync.Mutex
	cache map[string]bool
}

func NewSimpleIconsResolver() *SimpleIconsResolver {
	return newSimpleIconsResolver("https://cdn.simpleicons.org")
}

func newSimpleIconsResolver(baseURL string) *SimpleIconsResolver {
	return &SimpleIconsResolver{
		baseURL: strings.TrimSuffix(baseURL, "/"),
		client:  &http.Client{Timeout: 3 * time.Second},
		cache:   make(map[string]bool),
	}
}

// simpleIconsSlugs gives the Simple Icons name of applications whose image is named otherwise.
var simpleIconsSlugs = map[string]string{
	"traefik":         "traefikproxy",
	"node-red":        "nodered",
	"rustdesk-server": "rustdesk",
}

func (s *SimpleIconsResolver) Resolve(ctx context.Context, name string) (string, bool) {
	if slug, ok := simpleIconsSlugs[name]; ok {
		name = slug
	}
	url := fmt.Sprintf("%s/%s", s.baseURL, name)

	s.mu.Lock()
	found, cached := s.cache[name]
	s.mu.Unlock()
	if cached {
		return url, found
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodHead, url, nil)
	if err != nil {
		return "", false
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return "", false
	}
	_ = resp.Body.Close()

	switch {
	case resp.StatusCode == http.StatusOK:
		found = true
	case resp.StatusCode >= 400 && resp.StatusCode < 500:
		found = false
	default:
		// Server error or unexpected answer: do not remember it.
		return "", false
	}

	s.mu.Lock()
	s.cache[name] = found
	s.mu.Unlock()

	return url, found
}

// genericImageNames are image names too vague to identify an application:
// the owner is used instead (e.g. "vaultwarden/server" gives "vaultwarden").
var genericImageNames = map[string]bool{
	"server": true, "app": true, "web": true, "api": true,
	"latest": true, "cli": true, "core": true, "main": true,
}

// logoName derives the application name from an image reference,
// e.g. "docker.io/library/nextcloud:34-fpm" gives "nextcloud".
func logoName(image string) string {
	if image == "" {
		return ""
	}

	baseImage := strings.Split(image, ":")[0]
	parts := strings.Split(baseImage, "/")
	name := parts[len(parts)-1]

	if genericImageNames[name] && len(parts) > 1 {
		name = parts[len(parts)-2]
	}

	return strings.ToLower(name)
}

// resolveLogos queries the resolver once per distinct name, in parallel,
// and returns the logo URL found for each name.
func resolveLogos(ctx context.Context, logos LogoResolver, names []string) map[string]string {
	found := make(map[string]string, len(names))
	if logos == nil {
		return found
	}

	var (
		mu  sync.Mutex
		wg  sync.WaitGroup
		sem = make(chan struct{}, maxConcurrentLogoLookups)
	)

	for _, name := range names {
		wg.Add(1)
		sem <- struct{}{}
		go func(name string) {
			defer wg.Done()
			defer func() { <-sem }()

			if url, ok := logos.Resolve(ctx, name); ok {
				mu.Lock()
				found[name] = url
				mu.Unlock()
			}
		}(name)
	}
	wg.Wait()

	return found
}
