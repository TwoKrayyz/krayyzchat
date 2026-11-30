package route

import "github.com/gin-gonic/gin"

func Signup(routePath string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.File(routePath + "pages/signup.html")
	}
}