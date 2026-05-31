package controllers

import (
	"net/http"
	"project-golang-perpus/config"
	"project-golang-perpus/models"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

func KategoriPage(c *gin.Context) {
	session := sessions.Default(c)
	user := session.Get("user")

	if user == nil {
		c.Redirect(http.StatusSeeOther, "/")
		return
	}

	var kategori []models.Kategori
	config.DB.Find(&kategori)

	c.HTML(http.StatusOK, "kategori", gin.H{
		"user":     user,
		"title":    "Data Kategori",
		"content":  "kategori",
		"kategori": kategori,
	})
}

func TambahKategori(c *gin.Context) {
	namaKategori := c.PostForm("nama_kategori")

	kategori := models.Kategori{
		NamaKategori: namaKategori,
	}

	config.DB.Create(&kategori)
	c.Redirect(http.StatusSeeOther, "/kategori")
}

func EditKategori(c *gin.Context) {
	id := c.Param("id")
	namaKategori := c.PostForm("nama_kategori")

	var kategori models.Kategori
	if config.DB.First(&kategori, "id_kategori = ?", id).Error == nil {
		kategori.NamaKategori = namaKategori
		config.DB.Save(&kategori)
	}

	c.Redirect(http.StatusSeeOther, "/kategori")
}

func HapusKategori(c *gin.Context) {
	id := c.Param("id")
	config.DB.Delete(&models.Kategori{}, "id_kategori = ?", id)
	c.Redirect(http.StatusSeeOther, "/kategori")
}

func DetailKategori(c *gin.Context) {
	id := c.Param("id")
	var kategori models.Kategori
	config.DB.First(&kategori, "id_kategori = ?", id)
	c.JSON(http.StatusOK, kategori)
}
