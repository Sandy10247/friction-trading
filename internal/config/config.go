package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// Config holds process configuration loaded from the environment.
type Config struct {
	Server struct {
		Port string
		Env  string
	}

	Database struct {
		Host     string
		Port     string
		DB       string
		Username string
		Password string
		Schema   string
		SSLMode  string
	}

	Kite struct {
		API_KEY    string
		API_SECRET string
		Token      string
	}
}

// LoadConfig reads .env when present, then reads configuration from the environment.
// Existing environment variables take precedence over values in .env.
func LoadConfig() (*Config, error) {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("load .env: %w", err)
	}

	c := &Config{}
	c.Server.Port = os.Getenv("SERVER_PORT")
	c.Server.Env = os.Getenv("SERVER_ENV")
	c.Database.Host = os.Getenv("DATABASE_HOST")
	c.Database.Port = os.Getenv("DATABASE_PORT")
	c.Database.DB = os.Getenv("DATABASE_DB")
	c.Database.Username = os.Getenv("DATABASE_USERNAME")
	c.Database.Password = os.Getenv("DATABASE_PASSWORD")
	c.Database.Schema = os.Getenv("DATABASE_SCHEMA")
	c.Database.SSLMode = os.Getenv("DATABASE_SSLMODE")
	c.Kite.API_KEY = os.Getenv("KITE_API_KEY")
	c.Kite.API_SECRET = os.Getenv("KITE_API_SECRET")
	c.Kite.Token = os.Getenv("KITE_TOKEN")

	if c.Server.Port == "" {
		return nil, fmt.Errorf("missing required environment variable SERVER_PORT")
	}

	return c, nil
}
