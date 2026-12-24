package app

import (
	"context"
	"log/slog"
	"reflect"
	"sync"
	"time"

	"github.com/dokod-fr/quadboard/internal/domain"
)

// Catalog keeps the resources in memory so that HTTP requests stay fast,
// and refreshes them from the providers on demand.
type Catalog struct {
	registry *ProviderRegistry

	// refreshMu serializes scans: only one runs at a time.
	refreshMu sync.Mutex

	mu        sync.RWMutex
	resources []domain.Resource
	status    Status
	health    map[string]domain.HealthStatus // by resource ID, set by the Monitor
}

// Status describes the last successful scan.
type Status struct {
	// Version increases each time a scan changes the catalog; 0 before the first scan.
	Version uint64
	// ScannedAt is the time of the last successful scan, zero before the first one.
	ScannedAt time.Time
}

// Diff lists what a scan changed. Removed holds the resources as they were before the scan.
type Diff struct {
	Added   []domain.Resource
	Updated []domain.Resource
	Removed []domain.Resource
}

// Empty reports whether the scan changed nothing.
func (d Diff) Empty() bool {
	return len(d.Added) == 0 && len(d.Updated) == 0 && len(d.Removed) == 0
}

func NewCatalog(registry *ProviderRegistry) *Catalog {
	return &Catalog{
		registry:  registry,
		resources: make([]domain.Resource, 0),
	}
}

// Resources returns a copy of the cached resources, with their last known health.
func (c *Catalog) Resources() []domain.Resource {
	c.mu.RLock()
	defer c.mu.RUnlock()

	copied := make([]domain.Resource, len(c.resources))
	copy(copied, c.resources)
	for i := range copied {
		if health, ok := c.health[copied[i].ID]; ok {
			copied[i].Health = health
		}
	}

	return copied
}

// SetHealth replaces the health of the resources. It is kept apart from them:
// an application that stops answering is not a change of the catalog.
func (c *Catalog) SetHealth(health map[string]domain.HealthStatus) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.health = health
}

// Status returns the version and time of the last successful scan.
func (c *Catalog) Status() Status {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return c.status
}

// Refresh scans the providers and replaces the cached resources.
// Concurrent calls run one after the other. On error, the previous
// resources are kept and the status is left unchanged.
func (c *Catalog) Refresh() (Diff, error) {
	c.refreshMu.Lock()
	defer c.refreshMu.Unlock()

	newResources, err := c.registry.Resources()
	if err != nil {
		return Diff{}, err
	}
	if newResources == nil {
		newResources = make([]domain.Resource, 0)
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	diff := diffResources(c.resources, newResources)

	c.resources = newResources
	c.status.ScannedAt = time.Now()
	if !diff.Empty() || c.status.Version == 0 {
		c.status.Version++
	}

	return diff, nil
}

// diffResources compares two scans by resource ID.
func diffResources(before, after []domain.Resource) Diff {
	previous := make(map[string]domain.Resource, len(before))
	for _, r := range before {
		previous[r.ID] = r
	}

	var diff Diff
	for _, r := range after {
		old, existed := previous[r.ID]
		switch {
		case !existed:
			diff.Added = append(diff.Added, r)
		case !reflect.DeepEqual(old, r):
			diff.Updated = append(diff.Updated, r)
		}
		delete(previous, r.ID)
	}

	// What is left was not found by this scan.
	for _, r := range before {
		if _, removed := previous[r.ID]; removed {
			diff.Removed = append(diff.Removed, r)
		}
	}

	return diff
}

// Watch refreshes the catalog every interval until ctx is cancelled.
// It returns once the scan in progress, if any, has finished.
func (c *Catalog) Watch(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			diff, err := c.Refresh()
			if err != nil {
				slog.Warn("Catalog refresh failed, previous catalog kept", slog.Any("error", err))
				continue
			}
			if !diff.Empty() {
				slog.Info("Catalog updated",
					slog.Int("added", len(diff.Added)),
					slog.Int("updated", len(diff.Updated)),
					slog.Int("removed", len(diff.Removed)),
					slog.Uint64("version", c.Status().Version),
				)
			}
		}
	}
}
