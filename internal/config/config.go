// Package config holds the runtime configuration for homedeck, resolved from
// a combination of flags, environment variables and build-time defaults.
package config

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
)

// Config contains every setting the application needs to run.
type Config struct {
	// Host the HTTP server binds to.
	Host string
	// Port the HTTP server listens on.
	Port int
	// LogLevel controls the verbosity of application logs.
	LogLevel string
	// StaticDir is the directory served under /static.
	StaticDir string
	// TemplateDir is the directory containing HTML templates.
	TemplateDir string
	// StoreFile is the path of the file holding bookmarks.
	StoreFile string
	// StoreDriver selects the store backend: "json" or "sqlite".
	// When empty, the driver is inferred from the StoreFile extension.
	StoreDriver string

	// Version and GitCommit are resolved from the build via ldflags.
	Version   string
	GitCommit string
}

// Default returns a Config populated with safe defaults.
func Default() Config {
	return Config{
		Host:      envStr("HOMEDECK_HOST", "0.0.0.0"),
		Port:      envInt("HOMEDECK_PORT", 8080),
		LogLevel:  envStr("HOMEDECK_LOG_LEVEL", "info"),
		StaticDir: envStr("HOMEDECK_STATIC_DIR", "./static"),
		StoreFile: envStr("HOMEDECK_STORE_FILE", "./data/bookmarks.json"),
	}
}

// Addr renders the listen address in the form required by net/http.
func (c Config) Addr() string {
	return net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
}

// Validate checks the configuration and returns an error if anything is wrong.
func (c Config) Validate() error {
	var errs []string
	if c.Port < 0 || c.Port > 65535 {
		errs = append(errs, fmt.Sprintf("port %d is out of the valid range 0-65535", c.Port))
	}
	if strings.TrimSpace(c.Host) == "" {
		errs = append(errs, "host must not be empty")
	}
	switch c.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		errs = append(errs, fmt.Sprintf("log level %q is invalid (debug, info, warn, error)", c.LogLevel))
	}
	if c.StoreDriver != "" && c.StoreDriver != "json" && c.StoreDriver != "sqlite" {
		errs = append(errs, fmt.Sprintf("store driver %q is invalid (json, sqlite)", c.StoreDriver))
	}
	if len(errs) > 0 {
		return fmt.Errorf("invalid configuration: %s", strings.Join(errs, "; "))
	}
	return nil
}

// envStr reads a string value from the environment, falling back to def.
func envStr(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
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
