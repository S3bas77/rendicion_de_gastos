package models

import (
	"time"
)

// Grupo representa la tabla "grupos" en la base de datos.
type Grupo struct {
	ID          int       `gorm:"column:id;primaryKey;autoIncrement" json:"id" db:"id"`
	Nombre      string    `gorm:"column:nombre;type:varchar(255);not null" json:"nombre" db:"nombre"`
	Descripcion *string   `gorm:"column:descripcion;type:varchar(500)" json:"descripcion,omitempty" db:"descripcion"`
	Estado      string    `gorm:"column:estado;type:char(1);not null;default:'A'" json:"estado" db:"estado"`
	UserCreated string    `gorm:"column:user_created;type:varchar(255);not null" json:"user_created" db:"user_created"`
	DateCreated time.Time `gorm:"column:date_created;autoCreateTime" json:"date_created" db:"date_created"`
	UserUpdated *string   `gorm:"column:user_updated;type:varchar(255)" json:"user_updated,omitempty" db:"user_updated"`
	DateUpdated time.Time `gorm:"column:date_updated;autoUpdateTime" json:"date_updated" db:"date_updated"`
}

// TableName especifica el nombre de la tabla para GORM.
func (Grupo) TableName() string {
	return "grupos"
}
