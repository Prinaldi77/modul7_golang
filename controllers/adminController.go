package controllers

import (
	"net/http"
	"project-golang-perpus/config"
	"project-golang-perpus/models"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func AdminPage(c *gin.Context) {
	session := sessions.Default(c)
	user := session.Get("user")

	if user == nil {
		c.Redirect(http.StatusSeeOther, "/")
		return
	}

	var admin []models.Admin
	config.DB.Find(&admin)

	c.HTML(http.StatusOK, "admin", gin.H{
		"user":    user,
		"title":   "Data Admin",
		"content": "admin",
		"admin":   admin,
	})
}

func TambahAdmin(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password")
	nama := c.PostForm("nama")

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	admin := models.Admin{
		Username: username,
		Password: string(hashedPassword),
		Nama:     nama,
	}

	config.DB.Create(&admin)
	c.Redirect(http.StatusSeeOther, "/admin")
}

func EditAdmin(c *gin.Context) {
	id := c.Param("id")

	var admin models.Admin
	if config.DB.First(&admin, "id_admin = ?", id).Error == nil {
		admin.Username = c.PostForm("username")
		admin.Nama = c.PostForm("nama")
		
		password := c.PostForm("password")
		if password != "" {
			hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
			admin.Password = string(hashedPassword)
		}
		
		config.DB.Save(&admin)
	}

	c.Redirect(http.StatusSeeOther, "/admin")
}

func HapusAdmin(c *gin.Context) {
	id := c.Param("id")
	config.DB.Delete(&models.Admin{}, "id_admin = ?", id)
	c.Redirect(http.StatusSeeOther, "/admin")
}

func DetailAdmin(c *gin.Context) {
	id := c.Param("id")
	var admin models.Admin
	config.DB.First(&admin, "id_admin = ?", id)
	admin.Password = "" // Hide password
	c.JSON(http.StatusOK, admin)
}

func ProfilePage(c *gin.Context) {
	session := sessions.Default(c)
	user := session.Get("user")
	username := session.Get("username")

	if user == nil {
		c.Redirect(http.StatusSeeOther, "/")
		return
	}

	var admin models.Admin
	config.DB.Where("username = ?", username).First(&admin)

	c.HTML(http.StatusOK, "profile", gin.H{
		"user":    user,
		"title":   "My Profile",
		"content": "profile",
		"admin":   admin,
	})
}

func UpdateProfile(c *gin.Context) {
	session := sessions.Default(c)
	username := session.Get("username")

	var admin models.Admin
	config.DB.Where("username = ?", username).First(&admin)

	admin.Nama = c.PostForm("nama")
	admin.Username = c.PostForm("username")
	
	config.DB.Save(&admin)
	
	// Update session
	session.Set("user", admin.Nama)
	session.Set("username", admin.Username)
	session.Save()
	
	c.Redirect(http.StatusSeeOther, "/profile")
}

func UpdatePassword(c *gin.Context) {
	session := sessions.Default(c)
	username := session.Get("username")

	var admin models.Admin
	config.DB.Where("username = ?", username).First(&admin)

	oldPassword := c.PostForm("old_password")
	newPassword := c.PostForm("new_password")

	err := bcrypt.CompareHashAndPassword([]byte(admin.Password), []byte(oldPassword))
	if err == nil && newPassword != "" {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
		admin.Password = string(hashedPassword)
		config.DB.Save(&admin)
	}

	c.Redirect(http.StatusSeeOther, "/profile")
}
