package models

import "time"

// CuentaContable representa la tabla "cuenta_contable".
type CuentaContable struct {
    ID          int       `gorm:"column:id;primaryKey;autoIncrement" json:"id" db:"id"`
    AccountCode string    `gorm:"column:account_code;type:varchar(20);not null" json:"account_code" db:"account_code"`
    AccountName string    `gorm:"column:account_name;type:varchar(100);not null" json:"account_name" db:"account_name"`
    Status      string    `gorm:"column:status;type:char(1);default:'A';not null" json:"status" db:"status"`
    UserCreated string    `gorm:"column:user_created;type:varchar(50);not null" json:"user_created" db:"user_created"`
    DateCreated time.Time `gorm:"column:date_created;autoCreateTime" json:"date_created" db:"date_created"`
    UserUpdated *string   `gorm:"column:user_updated;type:varchar(50)" json:"user_updated,omitempty" db:"user_updated"`
    DateUpdated time.Time `gorm:"column:date_updated;autoUpdateTime" json:"date_updated" db:"date_updated"`
}

func (CuentaContable) TableName() string { return "cuenta_contable" }
