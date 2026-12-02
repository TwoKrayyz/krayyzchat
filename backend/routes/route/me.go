package route

import "github.com/gin-gonic/gin"

func Me(routePath string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.File(routePath + "pages/me.html")
	}
}