package cli

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/dokod-fr/quadboard/internal/app"
	"github.com/dokod-fr/quadboard/internal/auth"
	"github.com/dokod-fr/quadboard/internal/config"
	"github.com/dokod-fr/quadboard/internal/http"
	"github.com/dokod-fr/quadboard/internal/http/middleware"
	"github.com/dokod-fr/quadboard/internal/logging"
	"github.com/dokod-fr/quadboard/internal/providers/quadlet"
	"github.com/spf13/cobra"
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start HTTP server",
	RunE:  Run,
}

func Run(cmd *cobra.Command, args []string) error {
	// Arguments are valid once here: an error is not a usage error anymore
	cmd.SilenceUsage = true

	// Cancelled on SIGINT / SIGTERM (Ctrl+C, systemctl stop, podman stop)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, configPath, errCfg := config.Load()
	// An unusable configuration stops serve: starting with the defaults would
	// for instance drop the oidc block and leave the dashboard public.
	if errCfg != nil {
		return fmt.Errorf("configuration error, QuadBoard not started: %w", errCfg)
	}

	logger := logging.New(cfg.Logging.Level, cfg.Logging.Format)
	slog.SetDefault(logger)

	slog.Info("Starting QuadBoard")

	if configPath != "" {
		slog.Info("Configuration file loaded successfully", "path", configPath)
	} else {
		slog.Info("No configuration file found, using defaults and environment variables")
	}

	slog.Info("Logging initialized", slog.String("level", cfg.Logging.Level))
	slog.Debug("Server configuration",
		slog.Int("read_timeout", cfg.Server.ReadTimeout),
		slog.Int("write_timeout", cfg.Server.WriteTimeout))
	slog.Info("Quadlet provider initialized", slog.Any("paths", cfg.Providers.Quadlet.Paths))
	reportMissingDirs(cfg.Providers.Quadlet.Paths)

	// nil disables the logo guess: no request is made to cdn.simpleicons.org
	var logos quadlet.LogoResolver
	if cfg.Providers.Quadlet.GuessLogos {
		logos = quadlet.NewSimpleIconsResolver()
	} else {
		slog.Info("Logo guessing disabled")
	}

	// Initialize provider registry with Quadlet provider for now
	providerRegistry := app.NewProviderRegistry(
		quadlet.New(logos, cfg.Providers.Quadlet.Paths...),
	)

	catalog := app.NewCatalog(providerRegistry)

	// First refresh at start
	slog.Info("Performing initial catalog scan...")
	if _, err := catalog.Refresh(); err != nil {
		slog.Warn("Initial catalog scan failed or completed with warnings", "error", err)
	} else {
		slog.Info("Catalog populated successfully", "resources_count", len(catalog.Resources()))
	}

	var oidcInstance *auth.OIDC
	if cfg.Auth.OIDCEnabled() {
		slog.Info("Initializing OIDC authentication", "issuer", cfg.Auth.OIDC.Issuer)
		var err error
		oidcInstance, err = auth.NewOIDC(
			ctx,
			cfg.Auth.OIDC.Issuer,
			cfg.Auth.OIDC.ClientID,
			cfg.Auth.OIDC.ClientSecret,
			cfg.BaseURL,
			cfg.Auth.SecretKey,
			cfg.Auth.Secure,
		)
		if err != nil {
			return fmt.Errorf("failed to initialize OIDC: %w", err)
		}
	} else {
		slog.Info("Authentication disabled. All resources will be visible.")
	}

	trustedProxies, err := middleware.ParseTrustedProxies(cfg.Auth.TrustedProxies)
	if err != nil {
		return fmt.Errorf("invalid auth.trusted_proxies: %w", err)
	}
	if len(trustedProxies) > 0 {
		slog.Info("Identity headers accepted from trusted proxies", slog.Any("trusted_proxies", cfg.Auth.TrustedProxies))
	}

	router := http.NewRouter(catalog, oidcInstance, trustedProxies, &cfg)

	server := http.NewServer(cfg, router)

	// Background work, stopped with the server.
	var watcher sync.WaitGroup

	// Periodic scans, so that added, changed or removed Quadlets show up without restart
	if interval := cfg.Providers.RefreshInterval; interval > 0 {
		slog.Info("Periodic catalog refresh enabled", slog.Int("interval_seconds", interval))
		watcher.Add(1)
		go func() {
			defer watcher.Done()
			catalog.Watch(ctx, time.Duration(interval)*time.Second)
		}()
	} else {
		slog.Info("Periodic catalog refresh disabled: restart QuadBoard to see Quadlet changes")
	}

	// Checks that the applications answer, on their container network
	if interval := cfg.Health.Interval; interval > 0 {
		slog.Info("Application checks enabled", slog.Int("interval_seconds", interval))
		watcher.Add(1)
		go func() {
			defer watcher.Done()
			app.NewMonitor(catalog).Watch(ctx, time.Duration(interval)*time.Second)
		}()
	} else {
		slog.Info("Application checks disabled")
	}

	err = server.Run(ctx)

	// Also stop the watcher when the server failed on its own, then wait for
	// the scan in progress so that none is left running.
	stop()
	watcher.Wait()

	if err == nil {
		slog.Info("QuadBoard stopped")
	}
	return err
}

// reportMissingDirs logs once the Quadlet directories that do not exist:
// they are skipped silently at each scan, and picked up once created.
// The rootless default is often absent, so this only warns when no
// directory at all can be scanned.
func reportMissingDirs(paths []string) {
	var missing []string
	for _, path := range paths {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			missing = append(missing, path)
		}
	}
	switch {
	case len(missing) == 0:
	case len(missing) == len(paths):
		slog.Warn("No Quadlet directory found: the catalog stays empty until one is created",
			slog.Any("paths", missing))
	default:
		slog.Info("Quadlet directories not found, scanned again at each refresh",
			slog.Any("paths", missing))
	}
}

func init() {
	rootCmd.AddCommand(serveCmd)
}
