package models

import (
	"time"
)

// Subarea representa una subárea práctica legal o de negocio.
type Subarea struct {
	ID            int            `gorm:"primaryKey;column:id" json:"id"`
	IDArea        int            `gorm:"column:id_area;not null" json:"id_area"`
	PracticalArea *PracticalArea `gorm:"foreignKey:IDArea;references:ID" json:"practical_area,omitempty"`
	IDSubareaSAP  string         `gorm:"column:id_subarea_sap;size:10;not null;unique" json:"id_subarea_sap"`
	IDSubareaTM   string         `gorm:"column:id_subarea_tm;size:10;not null;unique" json:"id_subarea_tm"`
	SubareaName   string         `gorm:"column:subarea_name;size:30;not null" json:"subarea_name"`
	Estado        string         `gorm:"column:estado;size:1;not null;default:A" json:"estado"`
	UserCreated   string         `gorm:"column:user_created;size:50;not null" json:"user_created"`
	DateCreated   time.Time      `gorm:"column:date_created;autoCreateTime" json:"date_created"`
	UserUpdated   *string        `gorm:"column:user_updated;size:50" json:"user_updated,omitempty"`
	DateUpdated   time.Time      `gorm:"column:date_updated;autoUpdateTime" json:"date_updated"`
}

// TableName especifica el nombre de la tabla para GORM.
func (Subarea) TableName() string {
	return "subareas"
}
