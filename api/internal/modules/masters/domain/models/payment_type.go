package models

import "time"

type PaymentType struct {
	ID          int      `gorm:"primaryKey" json:"id"`
	SapCode        string    `gorm:"column:sap_code;size:60;not null" json:"sap_code"`
	Name        string    `gorm:"size:60;not null" json:"name"`
	Description string   `gorm:"size:100" json:"description,omitempty"`
	Status      string    `gorm:"size:1;not null;default:'A'" json:"status"`
	UserCreated *string   `gorm:"column:user_created;size:50" json:"user_created"`
	DateCreated time.Time `gorm:"column:date_created;autoCreateTime" json:"date_created"`
	UserUpdated *string   `gorm:"column:user_updated;size:50" json:"user_updated"`
	DateUpdated time.Time `gorm:"column:date_updated;autoUpdateTime" json:"date_updated"`
}

func (PaymentType) TableName() string {
	return "payment_type"
}
