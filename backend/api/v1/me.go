package v1

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"github.com/TwoKrayyz/krayyzchat/database"
)

func Me(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "you're not allowed to be here"})
		return
	}

	db, err := database.Database()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "error connecting to database with me route"})
		return
	}

	var username string

	result := db.QueryRow("SELECT username FROM users WHERE id = $1", userID).Scan(&username)
	if result != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Can't get user's info"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"username": username})
}