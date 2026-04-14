package models

import (
	"time"
)

type PracticalArea struct {
	ID             int       `gorm:"primaryKey;autoIncrement" json:"id"`
	BusinessUnitID int       `gorm:"column:business_unit_id;not null" json:"business_unit_id"`
	AreaCode       string    `gorm:"column:area_code;type:varchar(50)" json:"area_code"`
	AreaName       string    `gorm:"column:area_name;type:varchar(50)" json:"area_name"`

	ServiceID   *int      `gorm:"column:service_id" json:"service_id,omitempty"`
	Status      string    `gorm:"type:char(1);not null;default:'A'" json:"status"`
	UserCreated string    `gorm:"column:user_created;type:varchar(50)" json:"user_created"`
	DateCreated time.Time `gorm:"column:date_created;autoCreateTime" json:"date_created"`
	UserUpdated *string   `gorm:"column:user_updated;type:varchar(50)" json:"user_updated"`
	DateUpdated time.Time `gorm:"column:date_updated;autoUpdateTime" json:"date_updated"`
}


// TableName overrides the table name used by GORM
func (PracticalArea) TableName() string {
	return "practical_areas"
}


type Position struct {
	ID           uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	PositionCode string `gorm:"size:5;not null"         json:"position_code"`
	PositionName string `gorm:"size:50;not null"        json:"position_name"`
	Status       string `gorm:"type:char(1);not null;default:'A'" json:"status"`
}

func (Position) TableName() string {
	return "positions"
}
