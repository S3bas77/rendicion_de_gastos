// internal/modules/gastos/domain/models/proveedor.go
package models

import "time"

// Proveedor representa la tabla "proveedores" en la base de datos.
type Proveedor struct {
	ID          int       `gorm:"column:id;primaryKey;autoIncrement"         json:"id"             db:"id"`
	Nombre      string    `gorm:"column:nombre;type:varchar(150);not null"   json:"nombre"         db:"nombre"`
	NIT         string    `gorm:"column:nit;type:varchar(50);not null"       json:"nit"            db:"nit"`
	Status      string    `gorm:"column:status;type:char(1);not null;default:'A'" json:"status"   db:"status"`
	UserCreated *string   `gorm:"column:user_created;type:varchar(50)"       json:"user_created,omitempty" db:"user_created"`
	DateCreated time.Time `gorm:"column:date_created;autoCreateTime"         json:"date_created"   db:"date_created"`
	UserUpdated *string   `gorm:"column:user_updated;type:varchar(50)"       json:"user_updated,omitempty" db:"user_updated"`
	DateUpdated time.Time `gorm:"column:date_updated;autoUpdateTime"         json:"date_updated"   db:"date_updated"`
}

// TableName especifica el nombre de la tabla para GORM.
func (Proveedor) TableName() string { return "proveedores" }
