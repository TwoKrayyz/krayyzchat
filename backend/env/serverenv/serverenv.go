package serverenv

import (
	"os"
	"log"
	"github.com/joho/godotenv"
)

func Load() {
	err := godotenv.Load("./env/serverenv/server.env")
	if err != nil {
		log.Fatal("Error loading server.env file!", err)
	}
}

func Port() string {
	return os.Getenv("PORT")
}