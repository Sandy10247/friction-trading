package config_test

import (
	"testing"

	"friction-trading/internal/config"
)

func TestLoadConfig(t *testing.T) {
	t.Setenv("SERVER_PORT", "8080")
	t.Setenv("SERVER_ENV", "local")
	t.Setenv("DATABASE_HOST", "localhost")
	t.Setenv("DATABASE_PORT", "5432")
	t.Setenv("DATABASE_DB", "test")
	t.Setenv("DATABASE_USERNAME", "brandon")
	t.Setenv("DATABASE_PASSWORD", "macullum")
	t.Setenv("DATABASE_SCHEMA", "local")
	t.Setenv("DATABASE_SSLMODE", "disable")
	t.Setenv("KITE_API_KEY", "apiKeyFromZerodha")
	t.Setenv("KITE_API_SECRET", "apiSecreteFromZerodha")
	t.Setenv("KITE_TOKEN", "15056386")

	c, err := config.LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if c.Server.Port != "8080" || c.Database.DB != "test" || c.Kite.API_KEY != "apiKeyFromZerodha" {
		t.Fatalf("unexpected config: %+v", c)
	}
}

func TestLoadConfigMissingPort(t *testing.T) {
	t.Setenv("SERVER_PORT", "")

	if _, err := config.LoadConfig(); err == nil {
		t.Fatal("expected error when SERVER_PORT is unset")
	}
}
