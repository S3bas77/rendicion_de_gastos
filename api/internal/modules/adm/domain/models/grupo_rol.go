package models

import (
	"time"
)

// GrupoRol representa la tabla "grupo_roles" en la base de datos.
type GrupoRol struct {
	ID          int       `gorm:"column:id;primaryKey;autoIncrement" json:"id" db:"id"`
	GrupoID     int       `gorm:"column:grupo_id;not null" json:"grupo_id" db:"grupo_id"`
	RolID       int       `gorm:"column:rol_id;not null" json:"rol_id" db:"rol_id"`
	Estado      string    `gorm:"column:estado;type:char(1);not null;default:'A'" json:"estado" db:"estado"`
	UserCreated string    `gorm:"column:user_created;type:varchar(255);not null" json:"user_created" db:"user_created"`
	DateCreated time.Time `gorm:"column:date_created;autoCreateTime" json:"date_created" db:"date_created"`
	UserUpdated *string   `gorm:"column:user_updated;type:varchar(255)" json:"user_updated,omitempty" db:"user_updated"`
	DateUpdated time.Time `gorm:"column:date_updated;autoUpdateTime" json:"date_updated" db:"date_updated"`
}

// TableName especifica el nombre de la tabla para GORM.
func (GrupoRol) TableName() string {
	return "grupo_roles"
}
