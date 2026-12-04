package session

import (
	"os"
	"fmt"
	"github.com/joho/godotenv"
)

func Load() error {
	err := godotenv.Load("./internal/config/session/session.env")
	if err != nil {
		return fmt.Errorf("Error loading session.env file: %w", err)
	}

	return nil
}

func Key() string {
	return os.Getenv("SESSION_KEY")
}