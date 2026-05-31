package main

import (
	"net/http"

	"project-golang-perpus/config"
	"project-golang-perpus/controllers"
	"project-golang-perpus/render"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

func main() {
	// INIT GIN
	r := gin.Default()

	// CONNECT DATABASE
	config.ConnectDB()

	// SESSION
	store := cookie.NewStore([]byte("secret"))
	r.Use(sessions.Sessions("mysession", store))

	// STATIC FILE
	r.Static("/static", "./static")

	r.HTMLRender = render.LoadTemplates()

	/*
		| ---- LOGIN PAGE ----|
	*/
	r.GET("/", func(c *gin.Context) {
		session := sessions.Default(c)
		user := session.Get("user")

		// Jika sudah login redirect ke dashboard
		if user != nil {
			c.Redirect(http.StatusSeeOther, "/dashboard")
			return
		}

		c.HTML(http.StatusOK, "login", nil)
	})

	/*
		| --------------------- |
		| LOGIN PROCESS         |
		| --------------------- |
	*/
	r.POST("/login", controllers.Login)

	/*
		| --------------------- |
		| DASHBOARD             |
		| --------------------- |
	*/
	r.GET("/dashboard", controllers.Dashboard)

	/*
		| --------------------- |
		| LOGOUT                |
		| --------------------- |
	*/
	r.GET("/logout", controllers.Logout)

	/*
		| --------------------- |
		| SISWA                 |
		| --------------------- |
	*/
	r.GET("/siswa", controllers.SiswaPage)
	r.POST("/siswa/tambah", controllers.TambahSiswa)
	r.POST("/siswa/edit/:id", controllers.EditSiswa)
	r.GET("/siswa/hapus/:id", controllers.HapusSiswa)
	r.GET("/siswa/detail/:id", controllers.DetailSiswa)

	/*
		| --------------------- |
		| KATEGORI              |
		| --------------------- |
	*/
	r.GET("/kategori", controllers.KategoriPage)
	r.POST("/kategori/tambah", controllers.TambahKategori)
	r.POST("/kategori/edit/:id", controllers.EditKategori)
	r.GET("/kategori/hapus/:id", controllers.HapusKategori)
	r.GET("/kategori/detail/:id", controllers.DetailKategori)

	/*
		| --------------------- |
		| RAK                   |
		| --------------------- |
	*/
	r.GET("/rak", controllers.RakPage)
	r.POST("/rak/tambah", controllers.TambahRak)
	r.POST("/rak/edit/:id", controllers.EditRak)
	r.GET("/rak/hapus/:id", controllers.HapusRak)
	r.GET("/rak/detail/:id", controllers.DetailRak)

	/*
		| --------------------- |
		| BUKU                  |
		| --------------------- |
	*/
	r.GET("/buku", controllers.BukuPage)
	r.POST("/buku/tambah", controllers.TambahBuku)
	r.POST("/buku/edit/:id", controllers.EditBuku)
	r.GET("/buku/hapus/:id", controllers.HapusBuku)
	r.GET("/buku/detail/:id", controllers.DetailBuku)

	/*
		| --------------------- |
		| ADMIN & PROFILE       |
		| --------------------- |
	*/
	r.GET("/admin", controllers.AdminPage)
	r.POST("/admin/tambah", controllers.TambahAdmin)
	r.POST("/admin/edit/:id", controllers.EditAdmin)
	r.GET("/admin/hapus/:id", controllers.HapusAdmin)
	r.GET("/admin/detail/:id", controllers.DetailAdmin)
	
	r.GET("/profile", controllers.ProfilePage)
	r.POST("/profile/update", controllers.UpdateProfile)
	r.POST("/profile/password", controllers.UpdatePassword)

	/*
		| --------------------- |
		| BUKU TAMU             |
		| --------------------- |
	*/
	r.GET("/buku_tamu", controllers.BukuTamuPage)
	r.GET("/buku_tamu/hapus/:id", controllers.HapusBukuTamu)
	r.GET("/guestbook", controllers.PublicBukuTamuPage)
	r.POST("/guestbook/submit", controllers.SubmitBukuTamu)

	/*
		| --------------------- |
		| TRANSAKSI             |
		| --------------------- |
	*/
	r.GET("/transaksi", controllers.TransaksiPage)
	r.GET("/scan", controllers.ScanQRPage)
	r.POST("/transaksi/pinjam", controllers.ProcessPinjam)
	r.POST("/transaksi/kembali", controllers.ProcessKembali)

	/*
		| --------------------- |
		| LAPORAN               |
		| --------------------- |
	*/
	r.GET("/laporan", controllers.LaporanPage)

	/*
		| --------------------- |
		| KATALOG               |
		| --------------------- |
	*/
	r.GET("/katalog", controllers.KatalogPage)

	/*
		| --------------------- |
		| START SERVER          |
		| --------------------- |
	*/
	r.Run(":8080")
}
