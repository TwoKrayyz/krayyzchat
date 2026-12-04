package route

import "github.com/gin-gonic/gin"

func Index(routePath string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.File(routePath + "index.html")
	}
}