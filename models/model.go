package models

type ModelHead struct {
	ID        uint64   `gorm:"primary_key" json:"id"`                              //主键ID,创建无需输入
	CreatedAt JSONTime `gorm:"index" json:"createAt" `                             //创建时间,创建无需输入
	UpdatedAt JSONTime `gorm:"type:DATETIME ON UPDATE CURRENT_TIMESTAMP" json:"-"` //更新时间,创建无需输入
}
