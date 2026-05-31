package models

import "time"

type BukuTamu struct {
	IDTamu           int       `json:"id_tamu" gorm:"column:id_tamu;primaryKey;autoIncrement"`
	Nama             string    `json:"nama" gorm:"column:nama"`
	Instansi         string    `json:"instansi" gorm:"column:instansi"`
	TanggalKunjungan time.Time `json:"tanggal_kunjungan" gorm:"column:tanggal_kunjungan;type:date"`
	Keperluan        string    `json:"keperluan" gorm:"column:keperluan"`
}

func (BukuTamu) TableName() string {
	return "tb_buku_tamu"
}
