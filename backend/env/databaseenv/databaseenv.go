package databaseenv

import (
	"os"
	"log"
	"github.com/joho/godotenv"
)

func Load() {
	err := godotenv.Load("./env/databaseenv/database.env")
	if err != nil {
		log.Fatal("Failed to load database.env:", err)
	}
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

func DBName() string {
	return os.Getenv("DB_NAME")
}

func SSLMode() string {
	return os.Getenv("DB_SSLMODE")
}