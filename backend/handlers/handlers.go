package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/TwoKrayyz/krayyzchat/handlers/handler"
)

func Handlers(router *gin.Engine) {
	router.POST("/signup", handler.Signup)
	router.POST("/signin", handler.Signin)
}