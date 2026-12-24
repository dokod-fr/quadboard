package app

import (
	"context"
	"crypto/tls"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/dokod-fr/quadboard/internal/domain"
)

const (
	maxConcurrentChecks = 8
	checkTimeout        = 5 * time.Second
	// A single failure is not reported: it is often a container restarting.
	failuresBeforeUnreachable = 2
)

// Monitor checks that the applications of the catalog answer, on their
// container network: through the reverse proxy, the login page would answer
// for an application that is down.
type Monitor struct {
	catalog *Catalog
	client  *http.Client
	states  map[string]checkState // by resource ID; only used by Check
}

type checkState struct {
	health   domain.HealthStatus
	failures int
}

type checkResult int

const (
	answered checkResult = iota
	failed
	// unresolved: the container is stopped, or QuadBoard is not on its network.
	unresolved
)

func NewMonitor(catalog *Catalog) *Monitor {
	return &Monitor{
		catalog: catalog,
		client: &http.Client{
			Timeout: checkTimeout,
			// A redirect is an answer, and following it could leave the network.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
			Transport: &http.Transport{
				DisableKeepAlives: true,
				// Containers use self-signed certificates; nothing is sent nor read here.
				TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
			},
		},
		states: make(map[string]checkState),
	}
}

// Watch checks the applications now, then every interval until ctx is cancelled.
func (m *Monitor) Watch(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		m.Check(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// Check checks every application once and updates the catalog.
func (m *Monitor) Check(ctx context.Context) {
	var targets []domain.Resource
	for _, res := range m.catalog.Resources() {
		if res.Endpoint != nil && res.Kind != domain.KindService && res.Kind != domain.KindTask {
			targets = append(targets, res)
		}
	}

	results := make([]checkResult, len(targets))
	var wg sync.WaitGroup
	sem := make(chan struct{}, maxConcurrentChecks)
	for i, res := range targets {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			results[i] = m.probe(ctx, res.Endpoint.URL)
		}()
	}
	wg.Wait()

	// Interrupted checks say nothing about the applications.
	if ctx.Err() != nil {
		return
	}

	// Podman forgets the name of a stopped container. A name that does not
	// resolve only means so on the networks QuadBoard can see, which are those
	// where another name resolves.
	visible := make(map[string]bool)
	for i, res := range targets {
		if results[i] != unresolved {
			for _, network := range res.Endpoint.Networks {
				visible[network] = true
			}
		}
	}

	states := make(map[string]checkState, len(targets))
	health := make(map[string]domain.HealthStatus, len(targets))
	for i, res := range targets {
		previous, known := m.states[res.ID]
		if !known {
			previous.health = domain.HealthUnknown
		}

		state := previous
		switch {
		case results[i] == answered:
			state = checkState{health: domain.HealthHealthy}
		case results[i] == unresolved && !anyVisible(res.Endpoint.Networks, visible):
			state = checkState{health: domain.HealthUnknown}
		default:
			state.failures++
			if state.failures >= failuresBeforeUnreachable {
				state.health = domain.HealthUnreachable
			}
		}

		if state.health != previous.health && (state.health == domain.HealthUnreachable || previous.health == domain.HealthUnreachable) {
			slog.Info("Application health changed",
				slog.String("id", res.ID),
				slog.String("health", string(state.health)),
			)
		}
		states[res.ID] = state
		health[res.ID] = state.health
	}

	m.states = states
	m.catalog.SetHealth(health)
}

func anyVisible(networks []string, visible map[string]bool) bool {
	for _, network := range networks {
		if visible[network] {
			return true
		}
	}
	return false
}

func (m *Monitor) probe(ctx context.Context, url string) checkResult {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return failed
	}
	req.Header.Set("User-Agent", "QuadBoard")

	resp, err := m.client.Do(req)
	if err != nil {
		var dnsErr *net.DNSError
		if errors.As(err, &dnsErr) {
			return unresolved
		}
		var netErr net.Error
		var opErr *net.OpError
		if (errors.As(err, &netErr) && netErr.Timeout()) || (errors.As(err, &opErr) && opErr.Op == "dial") {
			return failed
		}
		// Connected, but this is not HTTP (WebSocket relay...): something answers.
		return answered
	}
	_ = resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return failed
	default:
		return answered
	}
}
