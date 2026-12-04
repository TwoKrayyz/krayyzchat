package middleware

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"github.com/gin-contrib/sessions"
)

func Auth(c *gin.Context) {
	session := sessions.Default(c)

	userID := session.Get("user_id")

	if userID == nil {
		c.Redirect(http.StatusSeeOther, "/signin")
		c.Abort()
		return
	}

	c.Set("user_id", userID)
	c.Next()
}