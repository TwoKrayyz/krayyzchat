package sessionsenv

import (
	"os"
	"log"
	"github.com/joho/godotenv"
)

func Load() {
	err := godotenv.Load("./env/sessionsenv/sessions.env")
	if err != nil {
		log.Fatal("Error loading server.env file!", err)
	}
}

func Key() string {
	return os.Getenv("SESSIONS_KEY")
}