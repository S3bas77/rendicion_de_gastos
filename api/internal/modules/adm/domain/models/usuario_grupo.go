package models

import (
	"time"
)

// UsuarioGrupo representa la tabla "usuario_grupo" en la base de datos.
type UsuarioGrupo struct {
	ID          int       `gorm:"column:id;primaryKey;autoIncrement" json:"id" db:"id"`
	UsuarioID   int       `gorm:"column:usuario_id;not null" json:"usuario_id" db:"usuario_id"`
	GrupoID     int       `gorm:"column:grupo_id;not null" json:"grupo_id" db:"grupo_id"`
	Estado      string    `gorm:"column:estado;type:char(1);not null;default:'A'" json:"estado" db:"estado"`
	UserCreated string    `gorm:"column:user_created;type:varchar(255);not null" json:"user_created" db:"user_created"`
	DateCreated time.Time `gorm:"column:date_created;autoCreateTime" json:"date_created" db:"date_created"`
	UserUpdated *string   `gorm:"column:user_updated;type:varchar(255)" json:"user_updated,omitempty" db:"user_updated"`
	DateUpdated time.Time `gorm:"column:date_updated;autoUpdateTime" json:"date_updated" db:"date_updated"`

	//Relaciones
	Usuario *Usuario `gorm:"foreignKey:UsuarioID;references:ID" json:"usuario,omitempty"`
	Grupo   *Grupo   `gorm:"foreignKey:GrupoID;references:ID" json:"grupo,omitempty"`
}

// TableName especifica el nombre de la tabla para GORM.
func (UsuarioGrupo) TableName() string {
	return "usuario_grupo"
}
