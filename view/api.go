package view

import (
	"net/http"

	"github.com/9maf4you/firewall/server"
	"github.com/gin-gonic/gin"
)

func Http() {
	v1 := router.Group("/v1")
	{
		v1.POST("/login", loginEndpoint)
		v1.POST("/submit", submitEndpoint)
		v1.POST("/read", readEndpoint)
	}
	r := gin.Default()
	r.GET("/api/v1/rules", func(c *gin.Context) {
		c.JSON(http.StatusOK, server.Server())
	})

	r.Run() // listen and serve on 0.0.0.0:8080 (for windows "localhost:8080")
}
