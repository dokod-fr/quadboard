package config

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	t.Run("Default only", func(t *testing.T) {
		t.Setenv("QUADBOARD_CONFIG_FILE", "")
		cfg, path, err := Load()
		if err != nil {
			t.Fatalf("Load() unexpected error: %v", err)
		}
		if path != "" {
			t.Errorf("Expected empty path, got: %s", path)
		}

		if cfg.Server.Address != "0.0.0.0:8080" {
			t.Errorf("Expected default address: 0.0.0.0:8080, got: %s", cfg.Server.Address)
		}
		if cfg.Logging.Level != "info" {
			t.Errorf("Expected default level: info, got: %s", cfg.Logging.Level)
		}
	})

	t.Run("YAML overrides defaults", func(t *testing.T) {
		dir := t.TempDir()
		yamlPath := filepath.Join(dir, "config.yaml")
		yamlContent := []byte(`
server:
  address: "127.0.0.1:9090"
  read_timeout: 15
logging:
  level: "debug"
providers:
  quadlet:
    paths:
      - /custom/quadlet/path
`)
		if err := os.WriteFile(yamlPath, yamlContent, 0644); err != nil {
			t.Fatalf("Failed to create test file: %v", err)
		}

		t.Setenv("QUADBOARD_CONFIG_FILE", yamlPath)

		cfg, path, err := Load()
		if err != nil {
			t.Fatalf("Load() unexpected error: %v", err)
		}
		if path != yamlPath {
			t.Errorf("Expected path %s, got: %s", yamlPath, path)
		}

		if cfg.Server.Address != "127.0.0.1:9090" {
			t.Errorf("Expected YAML address: 127.0.0.1:9090, got: %s", cfg.Server.Address)
		}
		if cfg.Logging.Level != "debug" {
			t.Errorf("Expected YAML level: debug, got: %s", cfg.Logging.Level)
		}
		if len(cfg.Providers.Quadlet.Paths) != 1 || cfg.Providers.Quadlet.Paths[0] != "/custom/quadlet/path" {
			t.Errorf("Invalid YAML paths: %v", cfg.Providers.Quadlet.Paths)
		}
	})

	t.Run("EnvVar overrides YAML", func(t *testing.T) {
		dir := t.TempDir()
		yamlPath := filepath.Join(dir, "config.yaml")
		yamlContent := []byte(`
server:
  address: "127.0.0.1:9090"
providers:
  quadlet:
    paths:
      - /etc/quadlet
`)
		if err := os.WriteFile(yamlPath, yamlContent, 0644); err != nil {
			t.Fatalf("Failed to create test file: %v", err)
		}

		t.Setenv("QUADBOARD_CONFIG_FILE", yamlPath)
		t.Setenv("QUADBOARD_SERVER_ADDRESS", "0.0.0.0:3000")
		t.Setenv("QUADBOARD_LOGGING_LEVEL", "error")
		t.Setenv("QUADBOARD_QUADLET_PATHS", "/var/run/quadlet, /opt/quadlet")

		cfg, _, err := Load()
		if err != nil {
			t.Fatalf("Load() unexpected error: %v", err)
		}

		if cfg.Server.Address != "0.0.0.0:3000" {
			t.Errorf("Expected EnvVar address: 0.0.0.0:3000, got: %s", cfg.Server.Address)
		}
		if cfg.Logging.Level != "error" {
			t.Errorf("Expected EnvVar level: error, got: %s", cfg.Logging.Level)
		}
		if len(cfg.Providers.Quadlet.Paths) != 2 || cfg.Providers.Quadlet.Paths[1] != "/opt/quadlet" {
			t.Errorf("Invalid EnvVar paths: %v", cfg.Providers.Quadlet.Paths)
		}
	})
}

func TestTrustedProxiesFromEnv(t *testing.T) {
	t.Setenv("QUADBOARD_CONFIG_FILE", "")
	t.Setenv("QUADBOARD_AUTH_TRUSTED_PROXIES", " 10.0.0.2 , 192.168.1.0/24,, ")

	cfg, _, err := Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}

	want := []string{"10.0.0.2", "192.168.1.0/24"}
	if len(cfg.Auth.TrustedProxies) != len(want) {
		t.Fatalf("Expected %v, got %v", want, cfg.Auth.TrustedProxies)
	}
	for i := range want {
		if cfg.Auth.TrustedProxies[i] != want[i] {
			t.Errorf("Expected %v, got %v", want, cfg.Auth.TrustedProxies)
		}
	}
}

func TestRefreshInterval(t *testing.T) {
	t.Setenv("QUADBOARD_CONFIG_FILE", "")

	cfg, _, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Providers.RefreshInterval != 30 {
		t.Errorf("Expected a default of 30 seconds, got %d", cfg.Providers.RefreshInterval)
	}

	t.Setenv("QUADBOARD_REFRESH_INTERVAL", "0")
	cfg, _, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Providers.RefreshInterval != 0 {
		t.Errorf("Expected 0 (disabled), got %d", cfg.Providers.RefreshInterval)
	}
}

// writeConfig writes content to a temporary config.yaml and points
// QUADBOARD_CONFIG_FILE at it.
func writeConfig(t *testing.T, content string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("QUADBOARD_CONFIG_FILE", path)
}

func TestLoadRejectsUnusableConfiguration(t *testing.T) {
	tests := []struct {
		name string
		yaml string // empty: no config file
		env  map[string]string
		want string // expected in the error message
	}{
		{
			name: "missing config file",
			env:  map[string]string{"QUADBOARD_CONFIG_FILE": "/nonexistent/config.yaml"},
			want: "failed to read configuration file",
		},
		{
			name: "invalid YAML",
			yaml: "auth:\n  oidc: [unclosed\n",
			want: "failed to parse YAML file",
		},
		{
			name: "oidc block without issuer",
			yaml: "base_url: https://board.example\nauth:\n  oidc:\n    client_id: quadboard\n",
			want: "auth.oidc.issuer is required",
		},
		{
			name: "oidc issuer from env without client id nor base url",
			env:  map[string]string{"QUADBOARD_AUTH_OIDC_ISSUER": "https://id.example"},
			want: "auth.oidc.client_id is required",
		},
		{
			name: "oidc client id from env alone",
			env:  map[string]string{"QUADBOARD_AUTH_OIDC_CLIENT_ID": "quadboard"},
			want: "auth.oidc.issuer is required",
		},
		{
			name: "integer env var not a number",
			env:  map[string]string{"QUADBOARD_REFRESH_INTERVAL": "30s"},
			want: "QUADBOARD_REFRESH_INTERVAL",
		},
		{
			name: "boolean env var not a boolean",
			env:  map[string]string{"QUADBOARD_AUTH_SECURE": "nope"},
			want: "QUADBOARD_AUTH_SECURE",
		},
		{
			name: "unknown logging level",
			yaml: "logging:\n  level: verbose\n",
			want: "logging.level",
		},
		{
			name: "negative refresh interval",
			env:  map[string]string{"QUADBOARD_REFRESH_INTERVAL": "-1"},
			want: "providers.refresh_interval",
		},
		{
			name: "zero timeout",
			yaml: "server:\n  read_timeout: 0\n",
			want: "server.read_timeout",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("QUADBOARD_CONFIG_FILE", "")
			if tt.yaml != "" {
				writeConfig(t, tt.yaml)
			}
			for k, v := range tt.env {
				t.Setenv(k, v)
			}

			_, _, err := Load()
			if err == nil {
				t.Fatalf("Load() succeeded, expected an error containing %q", tt.want)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("Load() error = %q, expected it to contain %q", err, tt.want)
			}
		})
	}
}

func TestOIDCEnabled(t *testing.T) {
	t.Run("disabled without oidc block nor variable", func(t *testing.T) {
		t.Setenv("QUADBOARD_CONFIG_FILE", "")
		cfg, _, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Auth.OIDCEnabled() {
			t.Error("Expected OIDC disabled")
		}
	})

	t.Run("enabled by a complete YAML block", func(t *testing.T) {
		writeConfig(t, `
base_url: https://board.example
auth:
  oidc:
    issuer: https://id.example
    client_id: quadboard
`)
		cfg, _, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		if !cfg.Auth.OIDCEnabled() {
			t.Error("Expected OIDC enabled")
		}
	})

	t.Run("enabled by environment variables only", func(t *testing.T) {
		t.Setenv("QUADBOARD_CONFIG_FILE", "")
		t.Setenv("QUADBOARD_BASE_URL", "https://board.example/")
		t.Setenv("QUADBOARD_AUTH_OIDC_ISSUER", "https://id.example")
		t.Setenv("QUADBOARD_AUTH_OIDC_CLIENT_ID", "quadboard")
		cfg, _, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		if !cfg.Auth.OIDCEnabled() || cfg.Auth.OIDC.Issuer != "https://id.example" {
			t.Errorf("Expected OIDC enabled from the environment, got %+v", cfg.Auth.OIDC)
		}
		if cfg.BaseURL != "https://board.example" {
			t.Errorf("Expected the trailing slash trimmed, got %q", cfg.BaseURL)
		}
	})

	t.Run("environment completes the YAML block", func(t *testing.T) {
		writeConfig(t, `
base_url: https://board.example
auth:
  oidc:
    issuer: https://id.example
`)
		t.Setenv("QUADBOARD_AUTH_OIDC_CLIENT_ID", "quadboard")
		cfg, _, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Auth.OIDC.ClientID != "quadboard" {
			t.Errorf("Expected client_id from the environment, got %q", cfg.Auth.OIDC.ClientID)
		}
	})
}

func TestDefaultQuadletPaths(t *testing.T) {
	t.Setenv("QUADBOARD_CONFIG_FILE", "")
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", "/home/alice")

	cfg, _, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"/etc/containers/systemd/", "/home/alice/.config/containers/systemd/"}
	if !slices.Equal(cfg.Providers.Quadlet.Paths, want) {
		t.Errorf("Expected %v, got %v", want, cfg.Providers.Quadlet.Paths)
	}

	t.Setenv("XDG_CONFIG_HOME", "/srv/config")
	cfg, _, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	if got := cfg.Providers.Quadlet.Paths[1]; got != "/srv/config/containers/systemd/" {
		t.Errorf("Expected XDG_CONFIG_HOME to be honoured, got %q", got)
	}
}

func TestQuadletPathsExpandHome(t *testing.T) {
	t.Setenv("HOME", "/home/alice")
	writeConfig(t, `
providers:
  quadlet:
    paths:
      - ~/.config/containers/systemd/
      - /etc/containers/systemd/
`)
	cfg, _, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"/home/alice/.config/containers/systemd", "/etc/containers/systemd/"}
	if !slices.Equal(cfg.Providers.Quadlet.Paths, want) {
		t.Errorf("Expected %v, got %v", want, cfg.Providers.Quadlet.Paths)
	}

	t.Setenv("QUADBOARD_QUADLET_PATHS", "~/quadlets, ~other/x")
	cfg, _, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	want = []string{"/home/alice/quadlets", "~other/x"}
	if !slices.Equal(cfg.Providers.Quadlet.Paths, want) {
		t.Errorf("Expected %v, got %v", want, cfg.Providers.Quadlet.Paths)
	}
}

func TestDozzleURL(t *testing.T) {
	for value, valid := range map[string]bool{
		"":                           true,
		"https://dozzle.example.com": true,
		"dozzle.example.com":         false,
		"javascript:alert(1)":        false,
	} {
		t.Setenv("QUADBOARD_UI_DOZZLE_URL", value)
		if _, _, err := Load(); (err == nil) != valid {
			t.Errorf("QUADBOARD_UI_DOZZLE_URL=%q: valid = %v, want %v (%v)", value, err == nil, valid, err)
		}
	}
}

func TestHealthInterval(t *testing.T) {
	cfg, _, err := Load()
	if err != nil || cfg.Health.Interval != 30 {
		t.Errorf("default interval = %d, %v, want 30", cfg.Health.Interval, err)
	}
	t.Setenv("QUADBOARD_HEALTH_INTERVAL", "0")
	if cfg, _, err = Load(); err != nil || cfg.Health.Interval != 0 {
		t.Errorf("interval = %d, %v, want 0", cfg.Health.Interval, err)
	}
	t.Setenv("QUADBOARD_HEALTH_INTERVAL", "-1")
	if _, _, err = Load(); err == nil {
		t.Error("a negative interval must be rejected")
	}
}
