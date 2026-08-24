package config

import (
	"fmt"
	"net"
	"os"
	"strings"
)

type Config struct{ Address string }

func Load() (Config, error) {
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "8080"
	}
	if _, err := net.LookupPort("tcp", port); err != nil {
		return Config{}, fmt.Errorf("invalid PORT %q: %w", port, err)
	}
	return Config{Address: ":" + port}, nil
}
