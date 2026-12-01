package main

import (
	"github.com/gin-gonic/gin"
	"github.com/TwoKrayyz/krayyzchat/routes"
	"github.com/TwoKrayyz/krayyzchat/handlers"
	"github.com/TwoKrayyz/krayyzchat/env/serverenv"
)

func main() {
	serverenv.Load()

	gin.SetMode(gin.DebugMode)

	router := gin.New()

	router.SetTrustedProxies([]string{"127.0.0.1"})

	routes.Routes(router)
	handlers.Handlers(router)

	router.Static("/public", "../frontend/public")

	router.Run(serverenv.Port())
}