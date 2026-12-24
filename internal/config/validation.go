package config

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// validate reports every inconsistency of cfg at once, so that serve refuses
// to start instead of running with a configuration the user did not intend.
func validate(cfg Config) error {
	var errs []error

	if cfg.Server.Address == "" {
		errs = append(errs, errors.New("server.address cannot be empty"))
	}
	if cfg.Server.ReadTimeout <= 0 {
		errs = append(errs, fmt.Errorf("server.read_timeout must be positive, got %d", cfg.Server.ReadTimeout))
	}
	if cfg.Server.WriteTimeout <= 0 {
		errs = append(errs, fmt.Errorf("server.write_timeout must be positive, got %d", cfg.Server.WriteTimeout))
	}

	switch strings.ToLower(cfg.Logging.Level) {
	case "debug", "info", "warn", "error":
	default:
		errs = append(errs, fmt.Errorf("logging.level must be debug, info, warn or error, got %q", cfg.Logging.Level))
	}
	switch strings.ToLower(cfg.Logging.Format) {
	case "text", "json":
	default:
		errs = append(errs, fmt.Errorf("logging.format must be text or json, got %q", cfg.Logging.Format))
	}

	if cfg.Providers.RefreshInterval < 0 {
		errs = append(errs, fmt.Errorf("providers.refresh_interval cannot be negative, got %d", cfg.Providers.RefreshInterval))
	}

	if cfg.Health.Interval < 0 {
		errs = append(errs, fmt.Errorf("health.interval cannot be negative, got %d", cfg.Health.Interval))
	}

	if raw := cfg.UI.DozzleURL; raw != "" {
		if u, err := url.Parse(raw); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			errs = append(errs, fmt.Errorf("ui.dozzle_url must be an http or https URL, got %q", raw))
		}
	}

	// An oidc block always enables authentication: an incomplete one must not
	// silently leave the dashboard public.
	if oidc := cfg.Auth.OIDC; oidc != nil {
		if oidc.Issuer == "" {
			errs = append(errs, errors.New("auth.oidc.issuer is required when the oidc block is set"))
		}
		if oidc.ClientID == "" {
			errs = append(errs, errors.New("auth.oidc.client_id is required when the oidc block is set"))
		}
		if cfg.BaseURL == "" {
			errs = append(errs, errors.New("base_url is required when OIDC is enabled (it builds the redirect URL)"))
		}
	}

	return errors.Join(errs...)
}
