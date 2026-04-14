package models

import "time"

// Supplier representa la tabla 'suppliers' en la base de datos.
type Supplier struct {
	ID                   int       `gorm:"primaryKey;column:id" json:"id"`
	BusinessUnitID       *int      `gorm:"column:business_unit_id" json:"business_unit_id"`
	SupplierSAPCode      string    `gorm:"column:supplier_sap_code;size:50;unique;not null" json:"supplier_sap_code"`
	SupplierName         string    `gorm:"column:supplier_name;size:100;not null" json:"supplier_name"`
    SupplierNIT          *string    `gorm:"column:supplier_nit" json:"supplier_nit"`
	SupplierTradeName    *string   `gorm:"column:supplier_trade_name;size:100" json:"supplier_trade_name"`
	RegionalID           *int      `gorm:"column:regional_id" json:"regional_id"`
	BusinessType         *string   `gorm:"column:business_type;size:20" json:"business_type"`
	BusinessPartnersType *string   `gorm:"column:business_parterns_type;size:20" json:"business_parterns_type"`
	IdentificationNumber *string   `gorm:"column:identification_number;size:20" json:"identification_number"`
	Email                *string   `gorm:"column:email;size:100" json:"email"`
	PhoneNumber          *string   `gorm:"column:phone_number;size:20" json:"phone_number"`
	Cellular             *string   `gorm:"column:cellular;size:30" json:"cellular"`
	BankName             string    `gorm:"column:bank_name;size:100" json:"bank_name"`
	BankAccount          *string   `gorm:"column:bank_account;size:20" json:"bank_account"`
	AssociatedAccount    *string   `gorm:"column:associated_account;size:20" json:"associated_account"`
	Currency             *string   `gorm:"column:currency;size:10" json:"currency"`
	Status               string    `gorm:"column:status;size:1;default:'A';not null" json:"status"`
	UserCreated          string    `gorm:"column:user_created;size:50;not null" json:"user_created"`
	DateCreated          time.Time `gorm:"column:date_created;autoCreateTime;not null" json:"date_created"`
	UserUpdated          *string   `gorm:"column:user_updated;size:50" json:"user_updated"`
	DateUpdated          time.Time `gorm:"column:date_updated;autoUpdateTime;not null" json:"date_updated"`

	BusinessUnit BusinessUnit `gorm:"foreignKey:BusinessUnitID;references:ID" json:"business_unit,omitempty"`
}

// TableName especifica el nombre de la tabla en la base de datos.
func (Supplier) TableName() string {
	return "suppliers"
}
