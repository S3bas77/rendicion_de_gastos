package models

import (
	"time"
)

type Regional struct {
	ID             int       `gorm:"primaryKey;column:id" json:"id"`
	BusinessUnitID int       `gorm:"column:business_unit_id" json:"business_unit_id"`
	Code           string    `gorm:"column:code;not null" json:"code"`
	Name           string    `gorm:"column:name;not null" json:"name"`
	Description    string    `gorm:"column:description;not null" json:"description"`
	Status         string    `gorm:"column:status" json:"status"`
	UserCreated    *string   `gorm:"column:user_created" json:"user_created,omitempty"`
	DateCreated    time.Time `gorm:"column:date_created;autoCreateTime" json:"date_created"`
	UserUpdated    *string   `gorm:"column:user_updated" json:"user_updated,omitempty"`
	DateUpdated    time.Time `gorm:"column:date_updated;autoUpdateTime" json:"date_updated"`
}

func (Regional) TableName() string {
	return "regionales"
}
