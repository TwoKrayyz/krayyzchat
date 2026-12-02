package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/TwoKrayyz/krayyzchat/api/v1"
	"github.com/TwoKrayyz/krayyzchat/middleware"
	"github.com/TwoKrayyz/krayyzchat/routes/route"
)

func Routes(router *gin.Engine) {
	routePath := "../frontend/public/"

	router.GET("/", route.Index(routePath))
	router.GET("/signup", route.Signup(routePath))
	router.GET("/signin", route.Signin(routePath))

	auth := router.Group("/")
	auth.Use(middleware.Auth)
	{
		auth.GET("/me", route.Me(routePath))
	}

	v1Group := router.Group("/api/v1/")
	v1Group.Use(middleware.Auth)
	{
		v1Group.GET("/me", v1.Me)
	}
}