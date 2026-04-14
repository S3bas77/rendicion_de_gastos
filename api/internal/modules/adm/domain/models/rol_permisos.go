package models

import (
	"time"
)

// RolPermiso representa la tabla "roles_permisos" en la base de datos.
type RolPermiso struct {
	ID          int       `gorm:"column:id;primaryKey;autoIncrement" json:"id" db:"id"`
	RolID       int       `gorm:"column:rol_id;not null" json:"rol_id" db:"rol_id"`
	PermisoID   int       `gorm:"column:permiso_id;not null" json:"permiso_id" db:"permiso_id"`
	Estado      string    `gorm:"column:estado;type:char(1);not null;default:'A'" json:"estado" db:"estado"`
	UserCreated string    `gorm:"column:user_created;type:varchar(255);not null" json:"user_created" db:"user_created"`
	DateCreated time.Time `gorm:"column:date_created;autoCreateTime" json:"date_created" db:"date_created"`
}

// TableName especifica el nombre de la tabla para GORM.
func (RolPermiso) TableName() string {
	return "roles_permisos"
}
