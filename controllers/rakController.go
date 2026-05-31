package controllers

import (
	"net/http"
	"project-golang-perpus/config"
	"project-golang-perpus/models"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

func RakPage(c *gin.Context) {
	session := sessions.Default(c)
	user := session.Get("user")

	if user == nil {
		c.Redirect(http.StatusSeeOther, "/")
		return
	}

	var rak []models.Rak
	config.DB.Find(&rak)

	c.HTML(http.StatusOK, "rak", gin.H{
		"user":    user,
		"title":   "Data Rak",
		"content": "rak",
		"rak":     rak,
	})
}

func TambahRak(c *gin.Context) {
	namaRak := c.PostForm("nama_rak")
	lokasi := c.PostForm("lokasi")

	rak := models.Rak{
		NamaRak: namaRak,
		Lokasi:  lokasi,
	}

	config.DB.Create(&rak)
	c.Redirect(http.StatusSeeOther, "/rak")
}

func EditRak(c *gin.Context) {
	id := c.Param("id")
	namaRak := c.PostForm("nama_rak")
	lokasi := c.PostForm("lokasi")

	var rak models.Rak
	if config.DB.First(&rak, "id_rak = ?", id).Error == nil {
		rak.NamaRak = namaRak
		rak.Lokasi = lokasi
		config.DB.Save(&rak)
	}

	c.Redirect(http.StatusSeeOther, "/rak")
}

func HapusRak(c *gin.Context) {
	id := c.Param("id")
	config.DB.Delete(&models.Rak{}, "id_rak = ?", id)
	c.Redirect(http.StatusSeeOther, "/rak")
}

func DetailRak(c *gin.Context) {
	id := c.Param("id")
	var rak models.Rak
	config.DB.First(&rak, "id_rak = ?", id)
	c.JSON(http.StatusOK, rak)
}
