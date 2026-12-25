package config

import "testing"

func TestDefault(t *testing.T) {
	cfg := Default()
	web := cfg.Web()

	if web.Port() != DefaultWebPort {
		t.Errorf("Expected port %d, got %d", DefaultWebPort, web.Port())
	}

	if web.HostName() != DefaultWebHostName {
		t.Errorf("Expected hostname %s, got %s", DefaultWebHostName, web.HostName())
	}
}

func TestWithPort(t *testing.T) {
	customPort := 3000
	cfg := Default(WithPort(customPort))
	web := cfg.Web()

	if web.Port() != customPort {
		t.Errorf("Expected port %d, got %d", customPort, web.Port())
	}
}

func TestMultipleOptions(t *testing.T) {
	port1 := 9000
	cfg := Default(WithPort(port1))
	web := cfg.Web()

	if web.Port() != port1 {
		t.Errorf("Expected port %d, got %d", port1, web.Port())
	}
}

func TestWebConfigGetters(t *testing.T) {
	cfg := Default()
	web := cfg.Web()

	if web.Port() == 0 {
		t.Error("Expected non-zero port")
	}

	if web.HostName() == "" {
		t.Error("Expected non-empty hostname")
	}
}

func TestDbConfigGetters(t *testing.T) {
	cfg := Default()
	db := cfg.DB()

	// DbName will be empty since there's no DbOption yet,
	// but we're testing the getter works
	_ = db.Name()
}
