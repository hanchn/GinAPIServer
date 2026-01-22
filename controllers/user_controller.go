package controllers

import (
	"GinAPIServer/config"
	"GinAPIServer/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// ListUsers renders the user list page (SSR)
func ListUsers(c *gin.Context) {
	var users []models.User
	config.DB.Find(&users)

	c.HTML(http.StatusOK, "index.html", gin.H{
		"title": "User List",
		"users": users,
	})
}

// CreateUser handles user creation (form submission)
func CreateUser(c *gin.Context) {
	name := c.PostForm("name")
	email := c.PostForm("email")

	user := models.User{Name: name, Email: email}
	config.DB.Create(&user)

	c.Redirect(http.StatusFound, "/")
}
