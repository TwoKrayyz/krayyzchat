package database

import (
	"fmt"
	"log"
	"database/sql"
	_ "github.com/lib/pq"
	"github.com/TwoKrayyz/krayyzchat/env/databaseenv"
)

func Database() *sql.DB {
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
		log.Fatal("Trouble with database connection:", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal("Something wrong with db ping:", err)
	}

	return db
}