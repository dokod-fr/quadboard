package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/dokod-fr/quadboard/internal/app"
	"github.com/dokod-fr/quadboard/internal/auth"
	"github.com/dokod-fr/quadboard/internal/config"
	"github.com/dokod-fr/quadboard/internal/domain"
)

type CatalogHandler struct {
	catalog *app.Catalog
	config  *config.Config
}

// Front-end resources
type ResourceView struct {
	domain.Resource
	Authorized  bool   `json:"Authorized"`
	DisplayName string `json:"DisplayName"`
}

func NewCatalogHandler(c *app.Catalog, cfg *config.Config) *CatalogHandler {
	return &CatalogHandler{
		catalog: c,
		config:  cfg,
	}
}

func (h *CatalogHandler) Serve(w http.ResponseWriter, r *http.Request) {
	rawResources := h.catalog.Resources()
	groups := h.userGroups(r)

	viewResources := make([]ResourceView, 0, len(rawResources))
	for _, res := range rawResources {
		if view, ok := h.view(res, groups); ok {
			viewResources = append(viewResources, view)
		}
	}

	w.Header().Set("Content-Type", "application/json")

	// Encoding directly into ResponseWriter improve performance
	if err := json.NewEncoder(w).Encode(viewResources); err != nil {
		http.Error(w, "Failed to encode catalog", http.StatusInternalServerError)
		return
	}
}

// userGroups returns the groups of the authenticated user, only if OIDC is activated.
func (h *CatalogHandler) userGroups(r *http.Request) []string {
	if h.config.Auth.OIDCEnabled() {
		if session, ok := auth.SessionFromContext(r.Context()); ok {
			return session.Groups
		}
	}
	return []string{}
}

// view returns what the user may see of res, and false when res must not be listed at all.
func (h *CatalogHandler) view(res domain.Resource, groups []string) (ResourceView, bool) {
	// 1. Mapping du libellé
	displayName := res.Group
	if displayName == "" {
		displayName = "Default"
	}
	if label, ok := h.config.UI.GroupLabels[res.Group]; ok {
		displayName = label
	}

	// Check right: No group or no authen means public
	isAuthorized := true
	if h.config.Auth.OIDCEnabled() && res.Group != "" {
		isAuthorized = contains(groups, res.Group)
	}

	if h.config.UI.HideUnauthorizedGroups && !isAuthorized {
		return ResourceView{}, false
	}

	// Show it self or not
	isQuadboard := strings.Contains(strings.ToLower(res.ID), "quadboard") || strings.EqualFold(res.Name, "quadboard") || strings.Contains(strings.ToLower(res.Name), "quadboard")
	if isQuadboard && !h.config.UI.ShowItSelf {
		return ResourceView{}, false
	}

	// Background services and tasks are only of interest to administrators.
	admin := isAdmin(h.config, groups)
	if (res.Kind == domain.KindService || res.Kind == domain.KindTask) && (!admin || !isAuthorized) {
		return ResourceView{}, false
	}
	if !admin {
		res.Source = ""
		res.Containers = nil
	}

	// The UI only greys out restricted resources: do not leak their URL,
	// description or metadata to users who may not access them.
	if !isAuthorized {
		res = domain.Resource{
			ID:    res.ID,
			Name:  res.Name,
			Group: res.Group,
		}
	}

	return ResourceView{
		Resource:    res,
		Authorized:  isAuthorized,
		DisplayName: displayName,
	}, true
}

/* ---- Helper ---- */

// isAdmin tells whether the user sees the technical details. Without
// authentication there are no users to tell apart: everything is public.
func isAdmin(cfg *config.Config, groups []string) bool {
	if !cfg.Auth.OIDCEnabled() {
		return true
	}
	return cfg.UI.AdminGroup != "" && contains(groups, cfg.UI.AdminGroup)
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
