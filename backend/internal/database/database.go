package database

import (
	"fmt"
	"database/sql"
	_ "github.com/lib/pq"
	"github.com/TwoKrayyz/krayyzchat/internal/config/database"
)

func Connect() (*sql.DB, error) {
	if err := database.Load(); err != nil {
		return nil, err
	}

	connection := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		database.Host(),
		database.Port(),
		database.User(),
		database.Password(),
		database.Name(),
		database.SSLMode(),
	)

	db, err := sql.Open(database.Driver(), connection)
	if err != nil {
		return nil, fmt.Errorf("Failed to open database connection: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()

		return nil, fmt.Errorf("Failed to ping database: %w", err)
	}

	return db, nil
}