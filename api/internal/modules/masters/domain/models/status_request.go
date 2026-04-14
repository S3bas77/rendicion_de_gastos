package models

import "time"

type StatusRequest struct {
	ID          uint      `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Orden       string    `gorm:"column:orden;size:255;not null;unique" json:"orden"`
	Descripcion string    `gorm:"column:descripcion;size:255;not null" json:"descripcion"`
	Next        string    `gorm:"column:next" json:"next"`
	Status      string    `gorm:"column:status" json:"status"`
	UserCreated string    `gorm:"column:user_created;type:varchar(255);not null" json:"user_created"`
	DateCreated time.Time `gorm:"column:date_created;autoCreateTime" json:"date_created"`
	UserUpdated *string   `gorm:"column:user_updated;type:varchar(255)" json:"user_updated,omitempty"`
	DateUpdated time.Time `gorm:"column:date_updated;autoUpdateTime" json:"date_updated"`
}

func (StatusRequest) TableName() string {
	return "estados_solicitudes"
}
