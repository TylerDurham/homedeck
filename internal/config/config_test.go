package config

import (
	"testing"
)

func TestDefault(t *testing.T) {
	t.Setenv("HOMEDECK_HOST", "127.0.0.1")
	t.Setenv("HOMEDECK_PORT", "9999")
	t.Setenv("HOMEDECK_LOG_LEVEL", "debug")

	cfg := Default()

	if cfg.Host != "127.0.0.1" {
		t.Errorf("Host = %q, want %q", cfg.Host, "127.0.0.1")
	}
	if cfg.Port != 9999 {
		t.Errorf("Port = %d, want 9999", cfg.Port)
	}
	if cfg.LogLevel != "debug" {
		t.Errorf("LogLevel = %q, want %q", cfg.LogLevel, "debug")
	}
}

func TestDefaultUsesFallbacks(t *testing.T) {
	// Clear any inherited values so the defaults are exercised.
	for _, k := range []string{"HOMEDECK_HOST", "HOMEDECK_PORT", "HOMEDECK_LOG_LEVEL"} {
		t.Setenv(k, "")
	}

	cfg := Default()

	if cfg.Host == "" {
		t.Error("expected a non-empty default Host")
	}
	if cfg.Port <= 0 || cfg.Port > 65535 {
		t.Errorf("Port = %d, want a valid default port", cfg.Port)
	}
	if cfg.LogLevel == "" {
		t.Error("expected a non-empty default LogLevel")
	}
}

func TestAddr(t *testing.T) {
	cfg := Default()
	cfg.Host = "127.0.0.1"
	cfg.Port = 8080

	want := "127.0.0.1:8080"
	if got := cfg.Addr(); got != want {
		t.Errorf("Addr() = %q, want %q", got, want)
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*Config)
		wantErr bool
	}{
		{
			name:    "valid defaults",
			mutate:  func(*Config) {},
			wantErr: false,
		},
		{
			name: "negative port",
			mutate: func(c *Config) {
				c.Port = -1
			},
			wantErr: true,
		},
		{
			name: "port out of range",
			mutate: func(c *Config) {
				c.Port = 99999
			},
			wantErr: true,
		},
		{
			name: "empty host",
			mutate: func(c *Config) {
				c.Host = "  "
			},
			wantErr: true,
		},
		{
			name: "invalid log level",
			mutate: func(c *Config) {
				c.LogLevel = "verbose"
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := Default()
			tt.mutate(&cfg)

			err := cfg.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestEnvInt(t *testing.T) {
	t.Setenv("TEST_PORT", "7070")

	if got := envInt("TEST_PORT", 8080); got != 7070 {
		t.Errorf("envInt = %d, want 7070", got)
	}

	t.Setenv("TEST_PORT", "not-a-number")

	if got := envInt("TEST_PORT", 8080); got != 8080 {
		t.Errorf("envInt with invalid value = %d, want 8080 (default)", got)
	}
}
