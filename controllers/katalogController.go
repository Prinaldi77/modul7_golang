package controllers

import (
	"net/http"
	"project-golang-perpus/config"
	"project-golang-perpus/models"

	"github.com/gin-gonic/gin"
)

func KatalogPage(c *gin.Context) {
	var buku []models.Buku
	config.DB.Preload("Kategori").Preload("Rak").Find(&buku)

	c.HTML(http.StatusOK, "katalog_public.html", gin.H{
		"buku": buku,
	})
}
