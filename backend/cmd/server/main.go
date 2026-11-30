package main

import (
	"github.com/gin-gonic/gin"
	"github.com/TwoKrayyz/krayyzchat/routes"
	"github.com/TwoKrayyz/krayyzchat/env/server"
)

func main() {
	gin.SetMode(gin.DebugMode)

	router := gin.New()

	router.SetTrustedProxies([]string{"127.0.0.1"})

	routes.Routes(router)

	router.Run(server.Port())
}