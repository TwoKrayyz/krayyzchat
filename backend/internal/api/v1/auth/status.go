package auth

import (
	"net/http"
	"github.com/gin-gonic/gin"
)

func Status(c *gin.Context) {
	_, err := c.Cookie("session")

	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"authorized": false,
		})

		return
	} else {
		c.JSON(http.StatusFound, gin.H{
			"authorized": true,
		})

		return
	}
}