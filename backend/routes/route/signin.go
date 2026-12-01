package route

import "github.com/gin-gonic/gin"

func Signin(routePath string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.File(routePath + "pages/signin.html")
	}
}