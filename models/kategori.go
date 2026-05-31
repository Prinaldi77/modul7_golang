package models

type Kategori struct {
	IDKategori   int    `json:"id_kategori" gorm:"column:id_kategori;primaryKey;autoIncrement"`
	NamaKategori string `json:"nama_kategori" gorm:"column:nama_kategori"`
}

func (Kategori) TableName() string {
	return "tb_kategori"
}
