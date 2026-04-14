package models

import "time"

type CurrencyType struct {
	ID          int       `gorm:"primaryKey;autoIncrement" json:"id"`
	CurrCode    string    `gorm:"size:10;not null" json:"curr_code"`
	CurrName    string    `gorm:"size:30;not null" json:"curr_name"`
	Status      string    `gorm:"size:1;not null;default:'A'" json:"status"`
	UserCreated *string   `gorm:"column:user_created;size:50" json:"user_created"`
	DateCreated time.Time `gorm:"column:date_created;autoCreateTime" json:"date_created"`
	UserUpdated *string   `gorm:"column:user_updated;size:50" json:"user_updated"`
	DateUpdated time.Time `gorm:"column:date_updated;autoUpdateTime" json:"date_updated"`
}

func (CurrencyType) TableName() string {
	return "currency_type"
}
