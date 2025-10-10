package routes

import (
	"github.com/gin-gonic/gin"
	"ccsp-futa-alumni/middlewares"
)

func RegisterProtected(rg *gin.RouterGroup) {
	// example protected endpoint for members
	rg.GET("/profile", middlewares.AuthRequired("member"), func(c *gin.Context) {
		role, _ := c.Get("role")
		c.JSON(200, gin.H{"message": "protected profile", "role": role})
	})

	// admin-only endpoint
	rg.DELETE("/admin/delete-user/:id", middlewares.AuthRequired("admin"), func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "admin action allowed"})
	})
}
