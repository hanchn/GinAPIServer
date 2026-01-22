package routers

import (
	"GinAPIServer/controllers"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	// Load HTML templates
	r.LoadHTMLGlob("templates/*.html")

	// Static files
	r.Static("/static", "./static")

	// Routes
	r.GET("/", controllers.ListUsers)
	r.POST("/users", controllers.CreateUser)

	return r
}
