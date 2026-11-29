package middleware

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/dokod-fr/quadboard/internal/auth"
)

// AuthMiddleware gère à la fois l'authentification par en-têtes (Reverse Proxy / Authelia)
// et l'authentification OIDC applicative en fallback.
// Les en-têtes ne sont pris en compte que si la requête vient d'un proxy de confiance.
func AuthMiddleware(o *auth.OIDC, trustedProxies TrustedProxies) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/login" || r.URL.Path == "/auth/callback" {
				next.ServeHTTP(w, r)
				return
			}

			// --- Use Authelia headers is already connected ---
			username := r.Header.Get("Remote-User")
			if username != "" && !trustedProxies.Contains(r.RemoteAddr) {
				// Anyone reaching QuadBoard directly could otherwise pick any identity.
				slog.Warn("Identity headers ignored: request does not come from a trusted proxy",
					"ip", r.RemoteAddr,
					"user", username,
				)
				username = ""
			}
			if username != "" {
				groupsHeader := r.Header.Get("Remote-Groups")
				var groups []string
				if groupsHeader != "" {
					// Authelia send groups with comma separator
					for _, g := range strings.Split(groupsHeader, ",") {
						groups = append(groups, strings.TrimSpace(g))
					}
				}

				slog.Debug("Authentification successed via reverse-proxy (headers)",
					"user", username,
					"groups", groups,
				)

				session := auth.Session{
					Username: username,
					Groups:   groups,
					Source:   "headers",
				}

				ctx := auth.WithSession(r.Context(), session)
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}

			// --- OIDC configuration ---
			if o != nil {
				session, err := o.GetSessionFromRequest(r)
				if err == nil {
					slog.Debug("Authentification successed via local session OIDC",
						"user", session.Username,
					)
					session.Source = "oidc"
					ctx := auth.WithSession(r.Context(), *session)
					next.ServeHTTP(w, r.WithContext(ctx))
					return
				}

				// API calls (fetch) cannot follow a redirect to the identity provider:
				// they get a 401 and the UI sends the browser to /login itself.
				if strings.HasPrefix(r.URL.Path, "/api/") || strings.Contains(r.Header.Get("Accept"), "application/json") {
					slog.Debug("OIDC session expired or missing on API call", "path", r.URL.Path, "error", err)
					http.Error(w, "Unauthorized: session expired or missing", http.StatusUnauthorized)
					return
				}

				slog.Info("OIDC session expired or missing, redirection to /login", "error", err)
				http.Redirect(w, r, "/login", http.StatusFound)
				return
			}

			// --- No headers and no OIDC conf ---
			slog.Warn("Access denied",
				"path", r.URL.Path,
				"ip", r.RemoteAddr,
			)
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte("Unauthorized: No authentication method available"))
		})
	}
}
