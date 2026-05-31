package controllers

import (
	"net/http"
	"project-golang-perpus/config"
	"project-golang-perpus/models"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

func BukuTamuPage(c *gin.Context) {
	session := sessions.Default(c)
	user := session.Get("user")

	if user == nil {
		c.Redirect(http.StatusSeeOther, "/")
		return
	}

	var tamu []models.BukuTamu
	config.DB.Order("tanggal_kunjungan desc").Find(&tamu)

	c.HTML(http.StatusOK, "buku_tamu", gin.H{
		"user":    user,
		"title":   "Buku Tamu",
		"content": "buku_tamu",
		"tamu":    tamu,
	})
}

func PublicBukuTamuPage(c *gin.Context) {
	c.HTML(http.StatusOK, "buku_tamu_public.html", gin.H{})
}

func SubmitBukuTamu(c *gin.Context) {
	tamu := models.BukuTamu{
		Nama:             c.PostForm("nama"),
		Instansi:         c.PostForm("instansi"),
		Keperluan:        c.PostForm("keperluan"),
		TanggalKunjungan: time.Now(),
	}

	config.DB.Create(&tamu)
	c.Redirect(http.StatusSeeOther, "/guestbook?success=1")
}

func HapusBukuTamu(c *gin.Context) {
	id := c.Param("id")
	config.DB.Delete(&models.BukuTamu{}, "id_tamu = ?", id)
	c.Redirect(http.StatusSeeOther, "/buku_tamu")
}
