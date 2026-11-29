package handlers

import (
	"encoding/json"
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/dokod-fr/quadboard/internal/app"
	"github.com/dokod-fr/quadboard/internal/domain"
)

// DefaultRefreshCooldown is the minimum delay between two scans requested through the API.
const DefaultRefreshCooldown = 10 * time.Second

// RefreshHandler triggers a catalog scan on demand (POST /api/v1/catalog/refresh).
type RefreshHandler struct {
	catalog  *app.Catalog
	views    *CatalogHandler
	cooldown time.Duration

	mu   sync.Mutex
	last time.Time
}

// RefreshResult counts the changes visible to the user who asked for the scan.
type RefreshResult struct {
	Added     int       `json:"added"`
	Updated   int       `json:"updated"`
	Removed   int       `json:"removed"`
	Version   uint64    `json:"version"`
	ScannedAt time.Time `json:"scannedAt"`
}

func NewRefreshHandler(c *app.Catalog, views *CatalogHandler, cooldown time.Duration) *RefreshHandler {
	return &RefreshHandler{catalog: c, views: views, cooldown: cooldown}
}

func (h *RefreshHandler) Serve(w http.ResponseWriter, r *http.Request) {
	// Scans read the disk and may query the logo CDN: limit how often users can trigger them.
	h.mu.Lock()
	if wait := h.cooldown - time.Since(h.last); !h.last.IsZero() && wait > 0 {
		h.mu.Unlock()
		w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(wait.Seconds()))))
		http.Error(w, "Catalog was refreshed recently, retry later", http.StatusTooManyRequests)
		return
	}
	h.last = time.Now()
	h.mu.Unlock()

	diff, err := h.catalog.Refresh()
	if err != nil {
		http.Error(w, "Catalog refresh failed, previous catalog kept", http.StatusInternalServerError)
		return
	}

	// Only count what this user would see: the answer must not reveal resources they may not list.
	groups := h.views.userGroups(r)
	listed := func(res domain.Resource) bool {
		_, ok := h.views.view(res, groups)
		return ok
	}

	status := h.catalog.Status()
	result := RefreshResult{Version: status.Version, ScannedAt: status.ScannedAt}
	for _, res := range diff.Added {
		if listed(res) {
			result.Added++
		}
	}
	for _, res := range diff.Removed {
		if listed(res) {
			result.Removed++
		}
	}
	for _, res := range diff.Updated {
		// Changes to a restricted resource are details too.
		if view, ok := h.views.view(res, groups); ok && view.Authorized {
			result.Updated++
		}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(result)
}
