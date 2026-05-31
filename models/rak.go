package models

type Rak struct {
	IDRak   int    `json:"id_rak" gorm:"column:id_rak;primaryKey;autoIncrement"`
	NamaRak string `json:"nama_rak" gorm:"column:nama_rak"`
	Lokasi  string `json:"lokasi" gorm:"column:lokasi"`
}

func (Rak) TableName() string {
	return "tb_rak"
}
