package database

import (
	"fmt"
	"database/sql"
	_ "github.com/lib/pq"
	"github.com/TwoKrayyz/krayyzchat/env/databaseenv"
)

func Database() (*sql.DB, error) {
	databaseenv.Load()

	connection := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		databaseenv.Host(),
		databaseenv.Port(),
		databaseenv.User(),
		databaseenv.Password(),
		databaseenv.DBName(),
		databaseenv.SSLMode(),
	)

	db, err := sql.Open(databaseenv.Driver(), connection)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}