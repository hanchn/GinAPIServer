package main

import (
	"GinAPIServer/config"
	"GinAPIServer/models"
	"GinAPIServer/routers"
)

func main() {
	// Initialize Database
	config.InitDB()

	// Auto Migrate
	config.DB.AutoMigrate(&models.User{})

	// Setup Router
	r := routers.SetupRouter()

	// Run Server
	r.Run(":8080")
}
