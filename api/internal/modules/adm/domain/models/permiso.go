package models

import (
	"time"
)

// Permiso representa la tabla "permisos" en la base de datos.
type Permiso struct {
	ID          int       `gorm:"column:id;primaryKey;autoIncrement" json:"id" db:"id"`
	Nombre      string    `gorm:"column:nombre;type:varchar(255);not null" json:"nombre" db:"nombre"`
	Descripcion *string   `gorm:"column:descripcion;type:varchar(500)" json:"descripcion,omitempty" db:"descripcion"`
	Ruta        string    `gorm:"column:ruta;type:varchar(100);not null;default:'/';" json:"ruta" db:"ruta"`
	Icono       string    `gorm:"column:icono;type:varchar(100);not null;default:'pi pi-fw pi-id-card';" json:"icono" db:"icono"`
	IDPadre     *int      `gorm:"column:id_padre" json:"id_padre,omitempty" db:"id_padre"`
	Orden       *int      `gorm:"column:orden" json:"orden,omitempty" db:"orden"`
	Tipo        string    `gorm:"column:tipo;type:char(1);not null;default:'M'" json:"tipo" db:"tipo"`
	Estado      string    `gorm:"column:estado;type:char(1);not null;default:'A'" json:"estado" db:"estado"`
	UserCreated string    `gorm:"column:user_created;type:varchar(255);not null" json:"user_created" db:"user_created"`
	DateCreated time.Time `gorm:"column:date_created;autoCreateTime" json:"date_created" db:"date_created"`
	UserUpdated *string   `gorm:"column:user_updated;type:varchar(255)" json:"user_updated,omitempty" db:"user_updated"`
	DateUpdated time.Time `gorm:"column:date_updated;autoUpdateTime" json:"date_updated" db:"date_updated"`
}

// TableName especifica el nombre de la tabla para GORM.
func (Permiso) TableName() string {
	return "permisos"
}
