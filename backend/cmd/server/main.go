package main

import (
	"log"
	"net/http"
	"github.com/gin-gonic/gin"
	"github.com/gin-contrib/sessions"
	"github.com/TwoKrayyz/krayyzchat/routes"
	"github.com/TwoKrayyz/krayyzchat/database"
	"github.com/TwoKrayyz/krayyzchat/handlers"
	"github.com/gin-contrib/sessions/postgres"
	"github.com/TwoKrayyz/krayyzchat/env/serverenv"
	"github.com/TwoKrayyz/krayyzchat/env/sessionsenv"
)

func main() {
	db, err := database.Database()
	if err != nil {
		log.Fatal("Error when connecting to database in main:", err)
	}
	defer db.Close()

	sessionsenv.Load()

	store, err := postgres.NewStore(db, []byte(sessionsenv.Key()))
	if err != nil {
		log.Fatal("Something's wrong with session store:", err)
	}

	store.Options(sessions.Options{
		Path:		"/",
		MaxAge:		86400,
		HttpOnly:	true,
		Secure:		false, // Change during production
		SameSite:	http.SameSiteLaxMode,
	})

	serverenv.Load()

	gin.SetMode(gin.DebugMode)

	router := gin.New()

	router.SetTrustedProxies([]string{"127.0.0.1"})

	router.Use(sessions.Sessions("session", store))

	routes.Routes(router)
	handlers.Handlers(router)

	router.Static("/public", "../frontend/public")

	router.Run(serverenv.Port())
}