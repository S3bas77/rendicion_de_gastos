package models

import "time"

type BusinessPartner struct {
	CardCode         string     `gorm:"column:card_code;primaryKey" json:"card_code"`
	CardName         string    `gorm:"column:card_name" json:"card_name"`
	CardForeignName  *string    `gorm:"column:card_foreign_name" json:"card_foreign_name"`
	FederalTaxID     *string    `gorm:"column:federal_tax_id" json:"federal_tax_id"`
	Currency         *string    `gorm:"column:currency" json:"currency"`
	CardType         *string    `gorm:"column:card_type" json:"card_type"`
	GroupCode        *int       `gorm:"column:group_code" json:"group_code"`
	Phone1           *string    `gorm:"column:phone1" json:"phone1"`
	Cellular         *string    `gorm:"column:cellular" json:"cellular"`
	EmailAddress     *string    `gorm:"column:email_address" json:"email_address"`
	Industry         *int64     `gorm:"column:industry" json:"industry"`
	DebitorAccount   *string    `gorm:"column:debitor_account" json:"debitor_account"`
	Properties1      *string    `gorm:"column:properties1" json:"properties1"`
	Properties2      *string    `gorm:"column:properties2" json:"properties2"`
	Properties3      *string    `gorm:"column:properties3" json:"properties3"`
	UClienPadre      *string    `gorm:"column:u_clien_padre" json:"u_clien_padre"`
	UEmbaIDTM        *string    `gorm:"column:u_emba_idtm" json:"u_emba_idtm"`
	Valid            *string    `gorm:"column:valid" json:"valid"`
	Frozen           *string    `gorm:"column:frozen" json:"frozen"`
	SyncUpdatedAt    time.Time  `gorm:"column:sync_updated_at;not null" json:"sync_updated_at"`
	CompanyDB        *string    `gorm:"column:company_db" json:"company_db"`
}