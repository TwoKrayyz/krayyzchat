package handler

import (
	"net/http"
	"github.com/gin-gonic/gin"
)

type SignupForm struct {
	Username	string	`form:"username" binding:"required"`
	Password	string	`form:"password" binding:"required"`
}

func Signup(c *gin.Context) {
	var signupData SignupForm

	err := c.ShouldBind(&signupData)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Having trouble binding to signupForm:", "error": err.Error()})
	}

	username := signupData.Username
	password := signupData.Password

	c.JSON(http.StatusOK, gin.H{"username": username, "password": password})
}