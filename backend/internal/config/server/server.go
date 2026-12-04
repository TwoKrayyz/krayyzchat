package server

import (
	"os"
	"fmt"
	"strings"
	"github.com/joho/godotenv"
)

func Load() error {
	err := godotenv.Load("./internal/config/server/server.env")
	if err != nil {
		return fmt.Errorf("server.env file failed to load: %w", err)
	}

	return nil
}

func Mode() string {
	return os.Getenv("GIN_MODE")
}

func TrustedProxies() []string {
	trustedProxies := os.Getenv("GIN_TRUSTED_PROXIES")

	return strings.Split(trustedProxies, ",")
}

func Port() string {
	return os.Getenv("GIN_PORT")
}