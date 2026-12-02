package handler

import (
	"log"
	"net/http"
	"github.com/gin-gonic/gin"
)

func Signin(c *gin.Context) {
	type SigninForm struct {
		Username	string	`form:"username" binding:"required"`
		Password	string	`form:"password" binding:"required"`
	}
	
	var signinData SigninForm

	if err := c.ShouldBind(&signinData); err != nil {
		log.Fatal("Error bidning signinData:", err)
	}

	username := signinData.Username
	password := signinData.Password

	c.JSON(http.StatusOK, gin.H{"username": username, "password": password})
}