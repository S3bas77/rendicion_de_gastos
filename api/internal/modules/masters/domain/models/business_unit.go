package models

import "time"

type BusinessUnit struct {
	ID          int       `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	SerieSap    string    `gorm:"column:serie_sap;not null" json:"serie_sap"`
	CompanyName string    `gorm:"column:company_name;type:varchar(200);not null" json:"company_name"`
	BranchID    int       `gorm:"column:branch_id;not null" json:"branch_id"`
	CompanyDb   string    `gorm:"column:company_db;not null" json:"company_db"`
	UserName    string    `gorm:"column:user_name;not null" json:"user_name"`
	Password    string    `gorm:"column:password;not null" json:"password"`
	EndPoint    string    `gorm:"column:end_point;not null" json:"end_point"`
	Status      string    `gorm:"column:status;type:varchar(1);not null;default:'A'" json:"status"`
	UserCreated *string   `gorm:"column:user_created;type:varchar(50)" json:"user_created"`
	DateCreated time.Time `gorm:"column:date_created;autoCreateTime" json:"date_created"`
	UserUpdated *string   `gorm:"column:user_updated;type:varchar(50)" json:"user_updated"`
	DateUpdated time.Time `gorm:"column:date_updated;autoUpdateTime" json:"date_updated"`
}

func (BusinessUnit) TableName() string {
	return "business_units"
}
