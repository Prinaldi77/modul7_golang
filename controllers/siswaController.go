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

func SiswaPage(c *gin.Context) {
	session := sessions.Default(c)
	user := session.Get("user")

	if user == nil {
		c.Redirect(http.StatusSeeOther, "/")
		return
	}

	var siswa []models.Siswa

	config.DB.Table("tb_siswa").Find(&siswa)

	c.HTML(http.StatusOK, "siswa", gin.H{
		"user":    user,
		"title":   "Data Siswa",
		"content": "siswa",
		"siswa":   siswa,
	})
}

func TambahSiswa(c *gin.Context) {
	nis := c.PostForm("nis")
	nama := c.PostForm("nama")
	jk := c.PostForm("jenis_kelamin")
	kelas := c.PostForm("kelas")
	alamat := c.PostForm("alamat")
	notelp := c.PostForm("no_telp")
	status := c.PostForm("status")

	file, err := c.FormFile("foto")

	filename := "default.png"

	if err == nil {
		ext := filepath.Ext(file.Filename)
		filename = fmt.Sprintf("%d%s", time.Now().Unix(), ext)
		c.SaveUploadedFile(file, "static/uploads/"+filename)
	}

	siswa := models.Siswa{
		NIS:          nis,
		Nama:         nama,
		JenisKelamin: jk,
		Kelas:        kelas,
		Alamat:       alamat,
		NoTelp:       notelp,
		Status:       status,
		Foto:         filename,
	}

	config.DB.Create(&siswa)

	c.Redirect(http.StatusSeeOther, "/siswa")
}

func EditSiswa(c *gin.Context) {
	id := c.Param("id")

	var siswa models.Siswa

	config.DB.First(&siswa, "id_siswa = ?", id)

	nis := c.PostForm("nis")
	nama := c.PostForm("nama")
	jk := c.PostForm("jenis_kelamin")
	kelas := c.PostForm("kelas")
	alamat := c.PostForm("alamat")
	notelp := c.PostForm("no_telp")
	status := c.PostForm("status")

	siswa.NIS = nis
	siswa.Nama = nama
	siswa.JenisKelamin = jk
	siswa.Kelas = kelas
	siswa.Alamat = alamat
	siswa.NoTelp = notelp
	siswa.Status = status

	file, err := c.FormFile("foto")

	if err == nil {
		ext := filepath.Ext(file.Filename)
		filename := fmt.Sprintf("%d%s", time.Now().Unix(), ext)
		c.SaveUploadedFile(file, "static/uploads/"+filename)
		siswa.Foto = filename
	}

	config.DB.Save(&siswa)

	c.Redirect(http.StatusSeeOther, "/siswa")
}

func HapusSiswa(c *gin.Context) {
	id := c.Param("id")

	var siswa models.Siswa

	config.DB.First(&siswa, "id_siswa = ?", id)

	config.DB.Delete(&siswa)

	c.Redirect(http.StatusSeeOther, "/siswa")
}

func DetailSiswa(c *gin.Context) {
	id := c.Param("id")

	var siswa models.Siswa

	config.DB.First(&siswa, "id_siswa = ?", id)

	c.JSON(http.StatusOK, siswa)
}

func GetIDSiswa(c *gin.Context) int {
	id, _ := strconv.Atoi(c.Param("id"))
	return id
}
