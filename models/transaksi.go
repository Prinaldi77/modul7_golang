package models

import "time"

type Transaksi struct {
	IDTransaksi    int               `json:"id_transaksi" gorm:"column:id_transaksi;primaryKey;autoIncrement"`
	IDSiswa        int               `json:"id_siswa" gorm:"column:id_siswa"`
	Siswa          Siswa             `gorm:"foreignKey:IDSiswa"`
	IDAdmin        int               `json:"id_admin" gorm:"column:id_admin"`
	Admin          Admin             `gorm:"foreignKey:IDAdmin"`
	TanggalPinjam  time.Time         `json:"tanggal_pinjam" gorm:"column:tanggal_pinjam;type:date"`
	TanggalKembali time.Time         `json:"tanggal_kembali" gorm:"column:tgl_kembali;type:date"`
	Status         string            `json:"status" gorm:"column:status"` // P / K / KS
	Detail         []DetailTransaksi `gorm:"foreignKey:IDTransaksi"`
}

func (Transaksi) TableName() string {
	return "tb_transaksi"
}



type DetailTransaksi struct {
	IDDetail    int    `json:"id_detail" gorm:"column:id_detail;primaryKey;autoIncrement"`
	IDTransaksi int    `json:"id_transaksi" gorm:"column:id_transaksi"`
	IDBuku      string `json:"id_buku" gorm:"column:id_buku"`
	Buku        Buku   `gorm:"foreignKey:IDBuku"`
	Jumlah      int    `json:"jumlah" gorm:"column:jumlah"`
	StatusBuku  string `json:"status_buku" gorm:"column:status_kembali"` // P / K
	Denda       int    `json:"denda" gorm:"column:denda"`
}

func (DetailTransaksi) TableName() string {
	return "tb_detail_transaksi"
}
