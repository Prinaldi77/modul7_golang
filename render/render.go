package render

import (
	"github.com/gin-contrib/multitemplate"
)

func LoadTemplates() multitemplate.Renderer {
	r := multitemplate.NewRenderer()

	// DASHBOARD
	r.AddFromFiles(
		"dashboard",
		"templates/index.html",
		"templates/dashboard.html",
	)

	// SISWA
	r.AddFromFiles(
		"siswa",
		"templates/index.html",
		"templates/siswa.html",
	)

	// LOGIN
	r.AddFromFiles(
		"login",
		"templates/login.html",
	)

	// KATEGORI
	r.AddFromFiles(
		"kategori",
		"templates/index.html",
		"templates/kategori.html",
	)

	// RAK
	r.AddFromFiles(
		"rak",
		"templates/index.html",
		"templates/rak.html",
	)

	// BUKU
	r.AddFromFiles(
		"buku",
		"templates/index.html",
		"templates/buku.html",
	)

	// ADMIN
	r.AddFromFiles(
		"admin",
		"templates/index.html",
		"templates/admin.html",
	)

	// PROFILE
	r.AddFromFiles(
		"profile",
		"templates/index.html",
		"templates/profile.html",
	)

	// BUKU TAMU
	r.AddFromFiles(
		"buku_tamu",
		"templates/index.html",
		"templates/buku_tamu.html",
	)

	// PUBLIC BUKU TAMU
	r.AddFromFiles(
		"buku_tamu_public.html",
		"templates/buku_tamu_public.html",
	)

	// TRANSAKSI
	r.AddFromFiles(
		"transaksi",
		"templates/index.html",
		"templates/transaksi.html",
	)

	// SCAN QR
	r.AddFromFiles(
		"scan_qr",
		"templates/index.html",
		"templates/scan_qr.html",
	)

	// LAPORAN
	r.AddFromFiles(
		"laporan",
		"templates/index.html",
		"templates/laporan.html",
	)

	// KATALOG PUBLIC
	r.AddFromFiles(
		"katalog_public.html",
		"templates/katalog_public.html",
	)

	return r
}
