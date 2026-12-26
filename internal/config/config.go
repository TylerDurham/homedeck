// Package config provides configuration management for the HomeDeck application.
// It uses the functional options pattern to allow flexible configuration setup.
package config

// DefaultWebPort is the default port for the web server (8080).
const DefaultWebPort = 8080

// DefaultWebHostName is the default hostname for the web server.
const DefaultWebHostName = "http://0.0.0.0"

// WebConfig holds configuration for the web server.
type WebConfig struct {
	port     int
	hostname string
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
	dbName string
}

// Name returns the configured database name.
func (db *DBConfig) Name() string {
	return db.dbName
}

// HomeDeckConfig is the main configuration structure for the HomeDeck application.
// It contains all configuration sections (web, database, etc.).
type HomeDeckConfig struct {
	web *WebConfig
	db  DBConfig
}

// Web returns the web server configuration.
func (c *HomeDeckConfig) Web() *WebConfig {
	return c.web
}

// DB returns the database configuration.
func (c *HomeDeckConfig) DB() DBConfig {
	return c.db
}

// ConfigOption is a function type that configures the HomeDeckConfig.
// It's used with the functional options pattern to allow flexible configuration.
type ConfigOption func(*HomeDeckConfig)

// WithPort returns a ConfigOption that sets the web server port.
func WithPort(p int) ConfigOption {
	return func(c *HomeDeckConfig) { c.web.port = p }
}

// Default creates a new HomeDeckConfig with default values.
// It applies all provided ConfigOptions in order to customize the configuration.
// If no options are provided, the configuration will use all defaults.
func Default(opts ...ConfigOption) *HomeDeckConfig {
	c := &HomeDeckConfig{
		web: &WebConfig{
			port:     DefaultWebPort,
			hostname: DefaultWebHostName,
		},
	}

	for _, opt := range opts {
		opt(c)
	}

	return c
}
