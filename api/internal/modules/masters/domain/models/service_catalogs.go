package models

import (
	"time"
)

type ServiceCatalog struct {
	ID           int       `gorm:"primaryKey;column:id" json:"id"`
	ServiceName  string    `gorm:"column:service_name" json:"service_name"`     // nombre del servicio
	Status       string    `gorm:"column:status" json:"status"`                 // 'A' = activo
	UserCreated  *string   `gorm:"column:user_created" json:"user_created,omitempty"`
	DateCreated  time.Time `gorm:"column:date_created;autoCreateTime" json:"date_created"`
	UserUpdated  *string   `gorm:"column:user_updated" json:"user_updated,omitempty"`
	DateUpdated  time.Time `gorm:"column:date_updated;autoUpdateTime" json:"date_updated"`
}

// TableName especifica el nombre exacto de la tabla en la base de datos.
func (ServiceCatalog) TableName() string {
	return "service_catalogs"
}
