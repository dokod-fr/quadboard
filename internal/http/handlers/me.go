package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/dokod-fr/quadboard/internal/auth"
	"github.com/dokod-fr/quadboard/internal/config"
)

type MeHandler struct {
	cfg *config.Config
}

func NewMeHandler(cfg *config.Config) *MeHandler {
	return &MeHandler{cfg: cfg}
}

func (h *MeHandler) Serve(w http.ResponseWriter, r *http.Request) {
	username := ""
	groups := make([]string, 0)

	if h.cfg.Auth.OIDCEnabled() {
		if session, ok := auth.SessionFromContext(r.Context()); ok {
			username = session.Username
			groups = session.Groups
		}
	}

	admin := isAdmin(h.cfg, groups)
	dozzleURL := ""
	if admin {
		dozzleURL = strings.TrimSuffix(h.cfg.UI.DozzleURL, "/")
	}

	response := struct {
		Username       string   `json:"username"`
		Groups         []string `json:"groups"`
		GroupByDefault bool     `json:"groupByDefault"`
		Admin          bool     `json:"admin"`
		DozzleURL      string   `json:"dozzleUrl"`
	}{
		Username:       username,
		Groups:         groups,
		GroupByDefault: h.cfg.UI.GroupByDefault,
		Admin:          admin,
		DozzleURL:      dozzleURL,
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "Failed to encode user", http.StatusInternalServerError)
	}
}
