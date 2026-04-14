package models

import "time"

// ===============================
//  rendicion_cabecera
// ===============================
type RendicionCabecera struct {
	ID              int        `gorm:"column:id;primaryKey;autoIncrement" json:"id" db:"id"`
	RegisterDate    *time.Time `gorm:"column:register_date"               json:"register_date,omitempty" db:"register_date"`
	RequestNumber   *string    `gorm:"column:request_number;type:varchar(50)"               json:"request_number,omitempty" db:"request_number"`
	RendicionNumber string     `gorm:"column:rendicion_number;type:varchar(50);not null;uniqueIndex" json:"rendicion_number" db:"rendicion_number"`
	EstadoRendicion *string    `gorm:"column:estado_rendicion;type:varchar(50)"             json:"estado_rendicion,omitempty" db:"estado_rendicion"`
	Status          string     `gorm:"column:status;type:char(1);not null;default:'A'"      json:"status" db:"status"`
	UserCreated     *string    `gorm:"column:user_created;type:varchar(50)"                 json:"user_created,omitempty" db:"user_created"`
	DateCreated     time.Time  `gorm:"column:date_created;autoCreateTime"                   json:"date_created" db:"date_created"`
	UserUpdated     *string    `gorm:"column:user_updated;type:varchar(50)"                 json:"user_updated,omitempty" db:"user_updated"`
	DateUpdated     time.Time  `gorm:"column:date_updated;autoUpdateTime"                   json:"date_updated" db:"date_updated"`

	// Relación opcional (Has Many)
	Detalles []RendicionDetalle `gorm:"foreignKey:RendicionCabeceraID" json:"detalles,omitempty"`
}

func (RendicionCabecera) TableName() string { return "rendicion_cabecera" }
