package controllers

import (
	"fmt"
	"net/http"
	"project-golang-perpus/config"
	"project-golang-perpus/models"
	"strconv"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

func TransaksiPage(c *gin.Context) {
	session := sessions.Default(c)
	user := session.Get("user")

	if user == nil {
		c.Redirect(http.StatusSeeOther, "/")
		return
	}

	var transaksi []models.Transaksi
	config.DB.Preload("Siswa").Preload("Admin").Preload("Detail").Preload("Detail.Buku").Order("id_transaksi desc").Find(&transaksi)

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

	c.HTML(http.StatusOK, "transaksi", gin.H{
		"user":      user,
		"title":     "Data Transaksi",
		"content":   "transaksi",
		"transaksi": transaksi,
	})
}

func ScanQRPage(c *gin.Context) {
	session := sessions.Default(c)
	user := session.Get("user")

	if user == nil {
		c.Redirect(http.StatusSeeOther, "/")
		return
	}

	var siswa []models.Siswa
	config.DB.Find(&siswa)

	c.HTML(http.StatusOK, "scan_qr", gin.H{
		"user":    user,
		"title":   "Scan QR Code",
		"content": "scan_qr",
		"siswa":   siswa,
	})
}

func ProcessPinjam(c *gin.Context) {
	idSiswa, _ := strconv.Atoi(c.PostForm("id_siswa"))
	qrcode := c.PostForm("qrcode")
	session := sessions.Default(c)
	username := session.Get("username")

	var admin models.Admin
	config.DB.Where("username = ?", username).First(&admin)

	var buku models.Buku
	if config.DB.Where("qr = ?", qrcode).First(&buku).Error != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Buku tidak ditemukan"})
		return
	}

	if buku.JumlahBukuTersedia <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Stok buku habis"})
		return
	}

	var totalDipinjam int64
	config.DB.Table("tb_detail_transaksi").
		Joins("JOIN tb_transaksi ON tb_transaksi.id_transaksi = tb_detail_transaksi.id_transaksi").
		Where("tb_transaksi.id_siswa = ? AND tb_detail_transaksi.status_kembali = 'P'", idSiswa).
		Count(&totalDipinjam)

	if totalDipinjam >= 3 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Siswa telah mencapai batas maksimal peminjaman (3 buku)"})
		return
	}

	trans := models.Transaksi{
		IDSiswa:        idSiswa,
		IDAdmin:        admin.IDAdmin,
		TanggalPinjam:  time.Now(),
		TanggalKembali: time.Now().AddDate(0, 0, 14),
		Status:         "P",
	}
	config.DB.Create(&trans)

	detail := models.DetailTransaksi{
		IDTransaksi: trans.IDTransaksi,
		IDBuku:      buku.IDBuku,
		Jumlah:      1,
		StatusBuku:  "P",
	}
	config.DB.Create(&detail)

	buku.JumlahBukuTersedia -= 1
	buku.JumlahBukuDipinjam += 1
	config.DB.Save(&buku)

	c.JSON(http.StatusOK, gin.H{"message": "Buku berhasil dipinjam!"})
}

func ProcessKembali(c *gin.Context) {
	qrcode := c.PostForm("qrcode")

	var buku models.Buku
	if config.DB.Where("qr = ?", qrcode).First(&buku).Error != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Buku tidak ditemukan"})
		return
	}

	var detail models.DetailTransaksi
	if config.DB.Where("id_buku = ? AND status_kembali = 'P'", buku.IDBuku).First(&detail).Error != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Buku ini tidak sedang dipinjam"})
		return
	}

	var trans models.Transaksi
	config.DB.First(&trans, "id_transaksi = ?", detail.IDTransaksi)

	denda := 0
	hariTerlambat := int(time.Since(trans.TanggalKembali).Hours() / 24)
	if hariTerlambat > 0 {
		denda = hariTerlambat * 1000 // Rp 1000 per hari
	}

	detail.StatusBuku = "K"
	detail.Denda = denda
	config.DB.Save(&detail)

	var remaining int64
	config.DB.Model(&models.DetailTransaksi{}).Where("id_transaksi = ? AND status_kembali = 'P'", trans.IDTransaksi).Count(&remaining)
	if remaining == 0 {
		trans.Status = "K"
		config.DB.Save(&trans)
	}

	buku.JumlahBukuTersedia += 1
	buku.JumlahBukuDipinjam -= 1
	config.DB.Save(&buku)

	msg := "Buku berhasil dikembalikan!"
	if denda > 0 {
		msg = fmt.Sprintf("Buku dikembalikan. Terlambat %d hari. Denda: Rp %d", hariTerlambat, denda)
	}

	c.JSON(http.StatusOK, gin.H{"message": msg})
}
