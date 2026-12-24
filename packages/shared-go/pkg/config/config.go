package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Service     string
	DatabaseURL string
	Port        string
	ReadTimeout time.Duration
}

func Load(service, defaultPort string) (Config, error) {
	c := Config{
		Service:     service,
		DatabaseURL: strings.TrimSpace(os.Getenv("DATABASE_URL")),
		Port:        strings.TrimSpace(os.Getenv("PORT")),
		ReadTimeout: 15 * time.Second,
	}
	if c.DatabaseURL == "" {
		return Config{}, fmt.Errorf("%s: DATABASE_URL is required", service)
	}
	if c.Port == "" {
		c.Port = defaultPort
	}
	if _, err := strconv.Atoi(c.Port); err != nil {
		return Config{}, fmt.Errorf("%s: invalid PORT %q", service, c.Port)
	}
	return c, nil
}
