package main

import (
	"log"
	"github.com/gin-gonic/gin"
	"github.com/TwoKrayyz/krayyzchat/routes"
	"github.com/TwoKrayyz/krayyzchat/database"
	"github.com/TwoKrayyz/krayyzchat/handlers"
	"github.com/TwoKrayyz/krayyzchat/env/serverenv"
)

func main() {
	db, err := database.Database()
	if err != nil {
		log.Fatal("Error when connecting to database in main:", err)
	}
	defer db.Close()

	serverenv.Load()

	gin.SetMode(gin.DebugMode)

	router := gin.New()

	router.SetTrustedProxies([]string{"127.0.0.1"})

	routes.Routes(router)
	handlers.Handlers(router)

	router.Static("/public", "../frontend/public")

	router.Run(serverenv.Port())
}