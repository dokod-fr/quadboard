package config

type Config struct {
	BaseURL   string          `yaml:"base_url"`
	Server    ServerConfig    `yaml:"server"`
	Logging   LoggingConfig   `yaml:"logging"`
	Providers ProvidersConfig `yaml:"providers"`
	Health    HealthConfig    `yaml:"health"`
	Auth      AuthConfig      `yaml:"auth"`
	UI        UIConfig        `yaml:"ui"`
}

type ServerConfig struct {
	Address      string `yaml:"address"`
	ReadTimeout  int    `yaml:"read_timeout"`
	WriteTimeout int    `yaml:"write_timeout"`
}

type LoggingConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
}

type ProvidersConfig struct {
	// RefreshInterval is the delay between two scans, in seconds. 0 disables periodic scans.
	RefreshInterval int           `yaml:"refresh_interval"`
	Quadlet         QuadletConfig `yaml:"quadlet"`
}

type HealthConfig struct {
	// Interval is the delay between two checks of the applications, in seconds. 0 disables them.
	Interval int `yaml:"interval"`
}

type QuadletConfig struct {
	Paths []string `yaml:"paths"`
	// GuessLogos looks up on cdn.simpleicons.org a logo for resources without icon nor logo.
	GuessLogos bool `yaml:"guess_logos"`
}

type AuthConfig struct {
	SecretKey string      `yaml:"secret_key"` // key to sign the session cookie HMAC
	Secure    bool        `yaml:"secure"`     // Be careful when setting this to false, as it will allow cookies to be sent over HTTP
	OIDC      *OIDCConfig `yaml:"oidc"`
	// IPs or CIDRs of the reverse proxies allowed to send Remote-User / Remote-Groups.
	// Empty means these headers are never trusted.
	TrustedProxies []string `yaml:"trusted_proxies"`
}

// OIDCEnabled tells whether authentication is enabled. Load guarantees that
// an enabled OIDC block has an issuer and a client ID.
func (a AuthConfig) OIDCEnabled() bool {
	return a.OIDC != nil
}

type OIDCConfig struct {
	Issuer       string `yaml:"issuer"`
	ClientID     string `yaml:"client_id"`
	ClientSecret string `yaml:"client_secret"`
}

type UIConfig struct {
	HideUnauthorizedGroups bool              `yaml:"hide_unauthorized_groups"`
	GroupLabels            map[string]string `yaml:"group_labels"`
	ShowItSelf             bool              `yaml:"show_self"` // show it self
	GroupByDefault         bool              `yaml:"group_by_default"`
	// AdminGroup sees the technical details, the logs link and the services without
	// a web interface. With OIDC and no admin group, nobody does.
	AdminGroup string `yaml:"admin_group"`
	// DozzleURL is the address of Dozzle, to link each resource to its logs. Empty: no link.
	DozzleURL string `yaml:"dozzle_url"`
}
