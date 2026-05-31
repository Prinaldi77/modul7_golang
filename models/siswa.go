package models

type Siswa struct {
	IDSiswa      int    `json:"id_siswa" gorm:"column:id_siswa;primaryKey"`
	NIS          string `json:"nis"`
	Nama         string `json:"nama"`
	JenisKelamin string `json:"jenis_kelamin"`
	Kelas        string `json:"kelas"`
	Alamat       string `json:"alamat"`
	NoTelp       string `json:"no_telp"`
	Status       string `json:"status"`
	Foto         string `json:"foto"`
}

func (Siswa) TableName() string {
	return "tb_siswa"
}
