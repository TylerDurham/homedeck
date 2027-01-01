// Package config provides configuration management for the HomeDeck application.
// It uses the functional options pattern to allow flexible configuration setup.
package config

import (
	"os"
	"strconv"
	"strings"
)

// DefaultWebPort is the default port for the web server (8080).
const DefaultWebPort = 8080

// DefaultWebHostName is the default hostname for the web server.
const DefaultWebHostName = "127.0.0.1"

// DefaultDBPath is the default location of the SQLite database file.
const DefaultDBPath = "./data/bookmarks.db"

// DefaultIconsDir is the default directory for user-supplied icon files.
const DefaultIconsDir = "./data/icons"

type HTTPProtocol string

const (
	HTTP  HTTPProtocol = "http"
	HTTPS HTTPProtocol = "https"
)

// WebConfig holds configuration for the web server.
type WebConfig struct {
	port         int
	hostname     string
	allowedHosts []string
}

// AllowedHosts returns the Host header values the web server accepts: the
// loopback names plus any configured through HTTP_ALLOWED_HOSTS.
func (web *WebConfig) AllowedHosts() []string {
	return append([]string{DefaultWebHostName, "localhost"}, web.allowedHosts...)
}

// HostName returns the configured hostname for the web server.
func (web *WebConfig) HostName() string {
	return web.hostname
}

// Port returns the configured port for the web server.
func (web *WebConfig) Port() int {
	return web.port
}

// DBConfig holds configuration for the database.
type DBConfig struct {
	path string
}

// Path returns the configured database file path.
func (db DBConfig) Path() string {
	return db.path
}

// IconsConfig holds configuration for the icons directory.
type IconsConfig struct {
	path string
}

// Path returns the configured icons directory path.
func (icons IconsConfig) Path() string {
	return icons.path
}

// SearchConfig holds configuration for search functionality.
type SearchConfig struct {
	searxngURL string
}

// SearxNGURL returns the configured SearXNG instance URL.
func (search SearchConfig) SearxNGURL() string {
	return search.searxngURL
}

type Args map[string]string

// HomeDeckConfig is the main configuration structure for the HomeDeck application.
// It contains all configuration sections (web, database, etc.).
type HomeDeckConfig struct {
	web      *WebConfig
	db       DBConfig
	icons    IconsConfig
	logLevel string
	search   SearchConfig
}

// Web returns the web server configuration.
func (c *HomeDeckConfig) Web() *WebConfig {
	return c.web
}

// DB returns the database configuration.
func (c *HomeDeckConfig) DB() DBConfig {
	return c.db
}

// Icons returns the icons configuration.
func (c *HomeDeckConfig) Icons() IconsConfig {
	return c.icons
}

// LogLevel returns the configured log level (e.g., "debug", "info", "warn", "error").
func (c *HomeDeckConfig) LogLevel() string {
	return c.logLevel
}

// Search returns the search configuration.
func (c *HomeDeckConfig) Search() SearchConfig {
	return c.search
}

// ConfigOption is a function type that configures the HomeDeckConfig.
// It's used with the functional options pattern to allow flexible configuration.
type ConfigOption func(*HomeDeckConfig)

// WithPort returns a ConfigOption that sets the web server port.
func WithPort(p int) ConfigOption {
	return func(c *HomeDeckConfig) { c.web.port = p }
}

// WithHostname returns a ConfigOption that sets the web server hostname.
func WithHostname(s string) ConfigOption {
	return func(c *HomeDeckConfig) { c.web.hostname = s }
}

// WithIconsDir returns a ConfigOption that sets the icons directory path.
func WithIconsDir(s string) ConfigOption {
	return func(c *HomeDeckConfig) { c.icons.path = s }
}

// WithLogLevel returns a ConfigOption that sets the log level.
func WithLogLevel(s string) ConfigOption {
	return func(c *HomeDeckConfig) { c.logLevel = s }
}

// WithSearxNGURL returns a ConfigOption that sets the SearXNG instance URL.
func WithSearxNGURL(s string) ConfigOption {
	return func(c *HomeDeckConfig) { c.search.searxngURL = s }
}

// Default creates a new HomeDeckConfig with default values.
// It applies all provided ConfigOptions in order to customize the configuration.
// If no options are provided, the configuration will use all defaults.
func Default(opts ...ConfigOption) *HomeDeckConfig {
	c := &HomeDeckConfig{
		web: &WebConfig{
			port:         envInt("HTTP_PORT", DefaultWebPort),
			hostname:     envStr("HTTP_HOSTNAME", DefaultWebHostName),
			allowedHosts: envHosts("HTTP_ALLOWED_HOSTS"),
		},
		db: DBConfig{
			path: envStr("DB_PATH", DefaultDBPath),
		},
		icons: IconsConfig{
			path: envStr("ICONS_DIR", DefaultIconsDir),
		},
		logLevel: envStr("LOG_LEVEL", "info"),
		search: SearchConfig{
			searxngURL: envStr("SEARXNG_URL", "https://searx.be"),
		},
	}

	for _, opt := range opts {
		opt(c)
	}

	return c
}

// envStr reads a string value from the environment, falling back to def.
func envStr(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}

// envHosts reads a comma-separated list of hostnames from the environment.
// Names are lowercased, since browsers send the Host header in lowercase.
func envHosts(key string) []string {
	var hosts []string
	for host := range strings.SplitSeq(os.Getenv(key), ",") {
		if host = strings.ToLower(strings.TrimSpace(host)); host != "" {
			hosts = append(hosts, host)
		}
	}
	return hosts
}

// envInt reads an integer value from the environment, falling back to def.
func envInt(key string, def int) int {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}
