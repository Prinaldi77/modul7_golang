package models

type Buku struct {
	IDBuku             string   `json:"id_buku" gorm:"column:id_buku;primaryKey"`
	ISBN               string   `json:"isbn" gorm:"column:isbn"`
	Judul              string   `json:"judul" gorm:"column:judul"`
	Pengarang          string   `json:"pengarang" gorm:"column:pengarang"`
	Penerbit           string   `json:"penerbit" gorm:"column:penerbit"`
	TahunTerbit        int      `json:"tahun_terbit" gorm:"column:tahun_terbit"`
	Stok               int      `json:"stok" gorm:"column:stok"`
	JumlahBukuTersedia int      `json:"jumlah_buku_tersedia" gorm:"column:jumlah_buku_tersedia"`
	JumlahBukuDipinjam int      `json:"jumlah_buku_dipinjam" gorm:"column:jumlah_buku_dipinjam"`
	IDRak              int      `json:"id_rak" gorm:"column:id_rak"`
	Rak                Rak      `gorm:"foreignKey:IDRak"`
	IDKategori         int      `json:"id_kategori" gorm:"column:id_kategori"`
	Kategori           Kategori `gorm:"foreignKey:IDKategori"`
	QRCode             string   `json:"qrcode" gorm:"column:qr"`
	Foto               string   `json:"foto" gorm:"column:cover"`
}

func (Buku) TableName() string {
	return "tb_buku"
}
