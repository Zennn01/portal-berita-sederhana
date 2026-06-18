package middleware

import "github.com/gin-gonic/gin"

func AdminAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if _, err := c.Cookie("admin_id"); err != nil {
			c.Redirect(302, "/admin/login")
			c.Abort()
			return
		}
		c.Next()
	}
}
