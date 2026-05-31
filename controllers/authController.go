package controllers

import (
	"net/http"

	"project-golang-perpus/config"

	"project-golang-perpus/models"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func Login(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password")

	var admin models.Admin

	// Cari username
	config.DB.Table("tb_admin").
		Where("username = ?", username).
		First(&admin)

	// Jika username tidak ditemukan
	if admin.IDAdmin == 0 {
		c.HTML(http.StatusOK, "login", gin.H{
			"error": "Username atau Password salah",
		})

		return
	}

	// Compare bcrypt password
	err := bcrypt.CompareHashAndPassword(
		[]byte(admin.Password),
		[]byte(password),
	)

	// Jika password salah
	if err != nil {
		c.HTML(http.StatusOK, "login", gin.H{
			"error": "Username atau Password salah",
		})

		return
	}

	// SESSION
	session := sessions.Default(c)

	session.Set("user", admin.Nama)
	session.Set("username", admin.Username)

	session.Save()

	c.Redirect(http.StatusSeeOther, "/dashboard")
}

func Dashboard(c *gin.Context) {
	session := sessions.Default(c)

	user := session.Get("user")

	if user == nil {
		c.Redirect(http.StatusSeeOther, "/")
		return
	}

	var totalBuku int64
	var totalSiswa int64
	var totalTransaksi int64

	config.DB.Table("tb_buku").Count(&totalBuku)
	config.DB.Table("tb_siswa").Count(&totalSiswa)
	config.DB.Table("tb_transaksi").Count(&totalTransaksi)

	var peminjamanData []struct {
		Tanggal string `json:"tanggal" gorm:"column:tanggal"`
		Total   int    `json:"total" gorm:"column:total"`
	}
	config.DB.Raw("SELECT DATE(tanggal_pinjam) as tanggal, COUNT(id_transaksi) as total FROM tb_transaksi GROUP BY DATE(tanggal_pinjam) ORDER BY tanggal ASC LIMIT 7").Scan(&peminjamanData)

	var tamuData []struct {
		Tanggal string `json:"tanggal" gorm:"column:tanggal"`
		Total   int    `json:"total" gorm:"column:total"`
	}
	config.DB.Raw("SELECT DATE(tanggal_kunjungan) as tanggal, COUNT(id_tamu) as total FROM tb_buku_tamu GROUP BY DATE(tanggal_kunjungan) ORDER BY tanggal ASC LIMIT 7").Scan(&tamuData)

	c.HTML(http.StatusOK, "dashboard", gin.H{
		"user":           user,
		"title":          "Dashboard",
		"content":        "dashboard",
		"totalBuku":      totalBuku,
		"totalSiswa":     totalSiswa,
		"totalTransaksi": totalTransaksi,
		"peminjamanData": peminjamanData,
		"tamuData":       tamuData,
	})
}

func Logout(c *gin.Context) {
	session := sessions.Default(c)

	session.Clear()
	session.Save()

	c.Redirect(http.StatusSeeOther, "/")
}
