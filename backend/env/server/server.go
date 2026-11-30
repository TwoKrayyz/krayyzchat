package server

import (
	"os"
	"log"
	"github.com/joho/godotenv"
)

func Port() string {
	err := godotenv.Load("./env/server/server.env")
	if err != nil {
		log.Fatal("Error loading server.env file!", err)
	}

	port := os.Getenv("PORT")

	return port
}