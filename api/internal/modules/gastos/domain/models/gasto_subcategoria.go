package models

import "time"

// GastoSubcategoria representa la tabla "gasto_subcategoria".
type GastoSubcategoria struct {
	ID int `gorm:"column:id;primaryKey;autoIncrement" json:"id" db:"id"`

	GastoCategoriaID int             `gorm:"column:gasto_categoria_id;not null" json:"gasto_categoria_id" db:"gasto_categoria_id"`
	GastoCategoria   *GastoCategoria `gorm:"foreignKey:GastoCategoriaID;references:ID" json:"gasto_categoria,omitempty"`

	CuentaContableID *int             `gorm:"column:cuenta_contable_id" json:"cuenta_contable_id,omitempty" db:"cuenta_contable_id"`
	CuentaContable   *CuentaContable  `gorm:"foreignKey:CuentaContableID;references:ID" json:"cuenta_contable,omitempty"`

	Name              *string   `gorm:"column:name;type:varchar(50)" json:"name,omitempty" db:"name"`                // NULLABLE según DDL
	CuentaContableNro *string   `gorm:"column:cuenta_contable_nro;type:varchar(20)" json:"cuenta_contable_nro,omitempty" db:"cuenta_contable_nro"` // NULLABLE según DDL
	Status            string    `gorm:"column:status;type:char(1);not null;default:A" json:"status" db:"status"`
	UserCreated       string    `gorm:"column:user_created;type:varchar(50);not null" json:"user_created" db:"user_created"`
	DateCreated       time.Time `gorm:"column:date_created;type:timestamptz;autoCreateTime" json:"date_created" db:"date_created"`
	UserUpdated       string    `gorm:"column:user_updated;type:varchar(50);not null" json:"user_updated" db:"user_updated"`
	DateUpdated       time.Time `gorm:"column:date_updated;type:timestamptz;autoUpdateTime" json:"date_updated" db:"date_updated"`
}

// TableName especifica el nombre exacto de la tabla.
func (GastoSubcategoria) TableName() string { return "gasto_subcategoria" }
