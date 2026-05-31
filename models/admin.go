package models

type Admin struct {
	IDAdmin  int    `json:"id_admin" gorm:"column:id_admin;primaryKey;autoIncrement"`
	Username string `json:"username" gorm:"column:username"`
	Password string `json:"password" gorm:"column:password"`
	Nama     string `json:"nama" gorm:"column:nama"`
}

func (Admin) TableName() string {
	return "tb_admin"
}
