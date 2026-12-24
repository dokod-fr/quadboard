package config

import (
	"os"
	"path/filepath"
)

func defaultConfig() Config {
	quadletPaths := []string{
		"/etc/containers/systemd/",
	}
	// Rootless Quadlets: $XDG_CONFIG_HOME/containers/systemd/, else ~/.config/containers/systemd/
	if dir, err := os.UserConfigDir(); err == nil {
		quadletPaths = append(quadletPaths, filepath.Join(dir, "containers", "systemd")+"/")
	}

	return Config{
		Server: ServerConfig{
			Address:      "0.0.0.0:8080",
			ReadTimeout:  5,
			WriteTimeout: 10,
		},
		Logging: LoggingConfig{
			Level:  "info",
			Format: "text",
		},
		Providers: ProvidersConfig{
			RefreshInterval: 30,
			Quadlet: QuadletConfig{
				Paths:      quadletPaths,
				GuessLogos: true,
			},
		},
		Health: HealthConfig{
			Interval: 30,
		},
		Auth: AuthConfig{
			SecretKey: "",
			Secure:    true, // Default to true for security; can be overridden for testing purposes
			OIDC:      nil,
			// Identity headers are ignored unless proxies are explicitly listed
			TrustedProxies: []string{},
		},
		UI: UIConfig{
			ShowItSelf:             false, // Default, no show quadboard
			GroupLabels:            map[string]string{},
			HideUnauthorizedGroups: false, // Default, show unauthorized group desactived
			GroupByDefault:         false, // Default, show flate view
		},
	}
}
