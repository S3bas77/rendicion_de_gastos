package models

import (
	"time"
)

type FlowDefinition struct {
	ID           uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Title        string    `gorm:"type:varchar(100);not null" json:"title"`
	Description  string    `gorm:"type:varchar(255);not null" json:"description"`
	Icon         string    `gorm:"type:varchar(30);not null" json:"icon"`
	ContainerID  string    `gorm:"type:varchar(255);not null" json:"container_id"`
	ProcessID    string    `gorm:"type:varchar(255);not null" json:"process_id"`
	Status       string    `gorm:"type:varchar(1);not null;default:'A'" json:"status"` // A=Activo, I=Inactivo
	UserCreated  string    `gorm:"type:varchar(50);not null" json:"-"`
	DateCreated  time.Time `gorm:"not null;default:current_timestamp" json:"-"`
	UserUpdated  string    `gorm:"type:varchar(50)" json:"-"`
	DateUpdated  time.Time `gorm:"not null;default:current_timestamp" json:"-"`
}

// TableName overrides the table name used by GORM
func (FlowDefinition) TableName() string {
	return "flow_definitions"
}
