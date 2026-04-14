package models

import "time"

// GastoCategoria representa la tabla "gasto_categoria".
type GastoCategoria struct {
    ID          int        `gorm:"column:id;primaryKey;autoIncrement" json:"id" db:"id"`
    Name        *string    `gorm:"column:name;type:varchar(50);unique" json:"name,omitempty" db:"name"` // NULLABLE en DDL
    Status      string     `gorm:"column:status;type:char(1);not null;default:A" json:"status" db:"status"`
    UserCreated string     `gorm:"column:user_created;type:varchar(50);not null" json:"user_created" db:"user_created"`
    DateCreated time.Time  `gorm:"column:date_created;type:timestamptz;autoCreateTime" json:"date_created" db:"date_created"`
    UserUpdated string     `gorm:"column:user_updated;type:varchar(50);not null" json:"user_updated" db:"user_updated"`
    DateUpdated time.Time  `gorm:"column:date_updated;type:timestamptz;autoUpdateTime" json:"date_updated" db:"date_updated"`
}

// TableName especifica el nombre exacto de la tabla.
func (GastoCategoria) TableName() string { return "gasto_categoria" }
