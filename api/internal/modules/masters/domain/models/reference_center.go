// internal/modules/masters/domain/models/reference_center.go
package models

import "time"

type ReferenceCenter struct {
	ID             int        `gorm:"primaryKey;column:id"                     json:"id"`
	BusinessUnitID int        `gorm:"column:business_unit_id;not null"         json:"business_unit_id" validate:"required"`
	CenterCode     string     `gorm:"column:center_code;size:100;not null"     json:"center_code"      validate:"required"`
	CenterName     string     `gorm:"column:center_name;size:255;not null"     json:"center_name"      validate:"required"`
	Status         string     `gorm:"column:status;type:char(1);default:A"     json:"status"           validate:"oneof=A I"`
	UserCreated    string     `gorm:"column:user_created;size:50"              json:"user_created,omitempty"`
	DateCreated    *time.Time `gorm:"column:date_created;autoCreateTime"       json:"date_created,omitempty"`
	UserUpdated    string     `gorm:"column:user_updated;size:50"              json:"user_updated,omitempty"`
	DateUpdated    *time.Time `gorm:"column:date_updated;autoUpdateTime"       json:"date_updated,omitempty"`
}

func (ReferenceCenter) TableName() string {
	return "reference_centers"
}
