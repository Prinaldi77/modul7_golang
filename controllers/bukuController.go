package controllers

import (
	"fmt"
	"net/http"
	"path/filepath"
	"project-golang-perpus/config"
	"project-golang-perpus/models"
	"strconv"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

func BukuPage(c *gin.Context) {
	session := sessions.Default(c)
	user := session.Get("user")

	if user == nil {
		c.Redirect(http.StatusSeeOther, "/")
		return
	}

	var buku []models.Buku
	config.DB.Preload("Kategori").Preload("Rak").Find(&buku)

	var kategori []models.Kategori
	config.DB.Find(&kategori)

	var rak []models.Rak
	config.DB.Find(&rak)

	c.HTML(http.StatusOK, "buku", gin.H{
		"user":     user,
		"title":    "Data Buku",
		"content":  "buku",
		"buku":     buku,
		"kategori": kategori,
		"rak":      rak,
	})
}

func TambahBuku(c *gin.Context) {
	idBuku := c.PostForm("id_buku")
	isbn := c.PostForm("isbn")
	judul := c.PostForm("judul")
	pengarang := c.PostForm("pengarang")
	penerbit := c.PostForm("penerbit")
	tahunTerbit, _ := strconv.Atoi(c.PostForm("tahun_terbit"))
	stok, _ := strconv.Atoi(c.PostForm("stok"))
	idKategori, _ := strconv.Atoi(c.PostForm("id_kategori"))
	idRak, _ := strconv.Atoi(c.PostForm("id_rak"))
	jumlahTersedia, _ := strconv.Atoi(c.PostForm("jumlah_buku_tersedia"))
	qrcode := c.PostForm("qrcode")

	if idBuku == "" {
		idBuku = fmt.Sprintf("BK-%d", time.Now().Unix())
	}
	if qrcode == "" {
		qrcode = fmt.Sprintf("QR_%s.png", idBuku)
	}

	file, err := c.FormFile("foto")
	filename := "-"
	if err == nil {
		ext := filepath.Ext(file.Filename)
		filename = fmt.Sprintf("buku-%d%s", time.Now().Unix(), ext)
		c.SaveUploadedFile(file, "static/uploads/"+filename)
	}

	buku := models.Buku{
		IDBuku:             idBuku,
		ISBN:               isbn,
		Judul:              judul,
		Pengarang:          pengarang,
		Penerbit:           penerbit,
		TahunTerbit:        tahunTerbit,
		Stok:               stok,
		IDKategori:         idKategori,
		IDRak:              idRak,
		JumlahBukuTersedia: jumlahTersedia,
		JumlahBukuDipinjam: 0,
		Foto:               filename,
		QRCode:             qrcode,
	}

	config.DB.Create(&buku)
	c.Redirect(http.StatusSeeOther, "/buku")
}

func EditBuku(c *gin.Context) {
	id := c.Param("id")

	var buku models.Buku
	if config.DB.First(&buku, "id_buku = ?", id).Error != nil {
		c.Redirect(http.StatusSeeOther, "/buku")
		return
	}

	buku.ISBN = c.PostForm("isbn")
	buku.Judul = c.PostForm("judul")
	buku.Pengarang = c.PostForm("pengarang")
	buku.Penerbit = c.PostForm("penerbit")
	buku.TahunTerbit, _ = strconv.Atoi(c.PostForm("tahun_terbit"))
	buku.Stok, _ = strconv.Atoi(c.PostForm("stok"))
	buku.IDKategori, _ = strconv.Atoi(c.PostForm("id_kategori"))
	buku.IDRak, _ = strconv.Atoi(c.PostForm("id_rak"))
	buku.JumlahBukuTersedia, _ = strconv.Atoi(c.PostForm("jumlah_buku_tersedia"))
	buku.QRCode = c.PostForm("qrcode")

	file, err := c.FormFile("foto")
	if err == nil {
		ext := filepath.Ext(file.Filename)
		filename := fmt.Sprintf("buku-%d%s", time.Now().Unix(), ext)
		c.SaveUploadedFile(file, "static/uploads/"+filename)
		buku.Foto = filename
	}

	config.DB.Save(&buku)
	c.Redirect(http.StatusSeeOther, "/buku")
}

func HapusBuku(c *gin.Context) {
	id := c.Param("id")
	config.DB.Delete(&models.Buku{}, "id_buku = ?", id)
	c.Redirect(http.StatusSeeOther, "/buku")
}

func DetailBuku(c *gin.Context) {
	id := c.Param("id")
	var buku models.Buku
	config.DB.First(&buku, "id_buku = ?", id)
	c.JSON(http.StatusOK, buku)
}
