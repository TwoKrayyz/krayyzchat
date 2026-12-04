package database

import (
	"os"
	"fmt"
	"github.com/joho/godotenv"
)

func Load() error {
	err := godotenv.Load("./internal/config/database/database.env")
	if err != nil {
		return fmt.Errorf("database.env file failed to load: %w", err)
	}

	return nil
}

func Driver() string {
	return os.Getenv("DB_DRIVER")
}

func Host() string {
	return os.Getenv("DB_HOST")
}

func Port() string {
	return os.Getenv("DB_PORT")
}

func User() string {
	return os.Getenv("DB_USER")
}

func Password() string {
	return os.Getenv("DB_PASSWORD")
}

func Name() string {
	return os.Getenv("DB_NAME")
}

func SSLMode() string {
	return os.Getenv("DB_SSLMODE")
}