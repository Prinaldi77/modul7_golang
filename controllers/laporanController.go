package controllers

import (
	"net/http"
	"project-golang-perpus/config"
	"project-golang-perpus/models"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

func LaporanPage(c *gin.Context) {
	session := sessions.Default(c)
	user := session.Get("user")

	if user == nil {
		c.Redirect(http.StatusSeeOther, "/")
		return
	}

	tanggalMulai := c.Query("tanggal_mulai")
	tanggalSelesai := c.Query("tanggal_selesai")

	var transaksi []models.Transaksi
	query := config.DB.Preload("Siswa").Preload("Admin").Preload("Detail").Preload("Detail.Buku")

	if tanggalMulai != "" && tanggalSelesai != "" {
		query = query.Where("tanggal_pinjam BETWEEN ? AND ?", tanggalMulai, tanggalSelesai)
	}

	query.Order("tanggal_pinjam desc").Find(&transaksi)

	// Calculate live denda for active loans
	for i := range transaksi {
		for j := range transaksi[i].Detail {
			if transaksi[i].Detail[j].StatusBuku == "P" {
				hariTerlambat := int(time.Since(transaksi[i].TanggalKembali).Hours() / 24)
				if hariTerlambat > 0 {
					transaksi[i].Detail[j].Denda = hariTerlambat * 1000
				} else {
					transaksi[i].Detail[j].Denda = 0
				}
			}
		}
	}

	c.HTML(http.StatusOK, "laporan", gin.H{
		"user":           user,
		"title":          "Laporan Transaksi",
		"content":        "laporan",
		"transaksi":      transaksi,
		"tanggalMulai":   tanggalMulai,
		"tanggalSelesai": tanggalSelesai,
	})
}
