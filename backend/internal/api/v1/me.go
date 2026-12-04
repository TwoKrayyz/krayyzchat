package v1

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"github.com/TwoKrayyz/krayyzchat/internal/database"
)

func Me(c *gin.Context) {
	var username string

	db, err := database.Connect()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Problem connecting to database",
		})

		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Not authorized",
		})

		return
	}

	result := db.QueryRow(
		"SELECT username FROM users WHERE id = $1",
		userID,
	).Scan(&username)
	if result != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Can't get user's info",
		})

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"username": username,
	})
}