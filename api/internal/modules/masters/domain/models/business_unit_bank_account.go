package models

import "time"

type BusinessUnitBankAccount struct {
	ID             int       `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	AccountNumber  string    `gorm:"column:account_number;type:varchar(50);not null;unique" json:"account_number" validate:"required"`
	BankName       string    `gorm:"column:bank_name;type:varchar(100);not null" json:"bank_name" validate:"required"`
	AccountType    string    `gorm:"column:account_type;type:varchar(50);not null" json:"account_type" validate:"required"`
	CurrencyTypeID int       `gorm:"column:currency_type_id;not null" json:"currency_type_id" validate:"required"`
	BusinessUnitID int       `gorm:"column:business_unit_id;not null" json:"business_unit_id" validate:"required"`
	Status         string    `gorm:"column:status;type:varchar(1);not null;default:'A'" json:"status" validate:"required,oneof=A I"`
	UserCreated    *string   `gorm:"column:user_created;type:varchar(50)" json:"user_created"`
	DateCreated    time.Time `gorm:"column:date_created;autoCreateTime" json:"date_created"`
	UserUpdated    *string   `gorm:"column:user_updated;type:varchar(50)" json:"user_updated"`
	DateUpdated    time.Time `gorm:"column:date_updated;autoUpdateTime" json:"date_updated"`
	IsDefault      bool      `gorm:"column:is_default" json:"is_default"`

	// Nuevo campo (NULL permitido)
	AssociatedAccountCode string `gorm:"column:associated_account_code;type:text" json:"associated_account_code" validate:"omitempty"`

	// Relaciones
	CurrencyType CurrencyType `gorm:"foreignKey:CurrencyTypeID" json:"currency_type"`
	BusinessUnit BusinessUnit `gorm:"foreignKey:BusinessUnitID" json:"business_unit"`
}

func (BusinessUnitBankAccount) TableName() string {
	return "business_units_bank_accounts"
}
