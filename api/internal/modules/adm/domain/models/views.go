package models

type BusinessPartnersView struct {
	ID                int    `gorm:"column:id" json:"id"`
	BusinessUnitID    string `gorm:"column:business_unit_id" json:"business_unit_id"`
	SapCode           string `gorm:"column:sap_code" json:"sap_code"`
	Name              string `gorm:"column:name" json:"name"`
	BankName          string `gorm:"column:bank_name" json:"bank_name"`
	BankAccount       string `gorm:"column:bank_account" json:"bank_account"`
	AssociatedAccount string `gorm:"column:associated_account" json:"associated_account"`
	SourceTable       string `gorm:"column:source_table" json:"source_table"`
}

func (BusinessPartnersView) TableName() string {
	return "business_partners_view"
}
