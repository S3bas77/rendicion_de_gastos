package models

import "time"

type SapCustomer struct {
    ID                   int       `gorm:"primaryKey;column:id" json:"id"`
    BusinessUnitID       int       `gorm:"column:business_unit_id" json:"business_unit_id"`
    CustomerSAPCode      string    `gorm:"column:customer_sap_code;size:50;unique;not null" json:"customer_sap_code"`
    CustomerName         string    `gorm:"column:customer_name;size:100;not null" json:"customer_name"`
    CustomerTradeName    string    `gorm:"column:customer_trade_name;size:100" json:"customer_trade_name"`
    RegionalID           int       `gorm:"column:regional_id" json:"regional_id"`
    BusinessType         string    `gorm:"column:business_type;size:20" json:"business_type"`
    BusinessPartnersType string    `gorm:"column:business_parterns_type;size:10" json:"business_parterns_type"`
    IdentificationNumber string    `gorm:"column:identification_number;size:20" json:"identification_number"`
    Mail                 string    `gorm:"column:mail;size:100" json:"mail"`
    PhoneNumber          string    `gorm:"column:phone_number;size:20" json:"phone_number"`
    Cellular             string    `gorm:"column:cellular;size:20" json:"cellular"`
    BankName             string    `gorm:"column:bank_name" json:"bank_name"`
    BankAccount          string    `gorm:"column:bank_account;size:20" json:"bank_account"`
    AssociatedAccount    string    `gorm:"column:associated_account;size:20" json:"associated_account"`
    Currency             string    `gorm:"column:currency;size:10" json:"currency"`
    CfgExpenseLimit      float64   `gorm:"column:cfg_expense_limit;type:numeric(10,2)" json:"cfg_expense_limit"`
    CfgExpenseLimitDays  int       `gorm:"column:cfg_expense_limit_days;default:0" json:"cfg_expense_limit_days"`
    CfgMoraLimitAmount   float64   `gorm:"column:cfg_mora_limit_amount;type:numeric(10,2)" json:"cfg_mora_limit_amount"`
    CfgMoraLimitDays     int       `gorm:"column:cfg_mora_limit_days;default:0" json:"cfg_mora_limit_days"`
    CfgLimitDateReport   time.Time `gorm:"column:cfg_limit_date_report" json:"cfg_limit_date_report"`
    CfgDiaMesRendition   int       `gorm:"column:cfg_dia_mes_rendition;default:0" json:"cfg_dia_mes_rendition"`
    ContactName          string    `gorm:"column:contact_name;size:100" json:"contact_name"`
    ContactEmail         string    `gorm:"column:contact_email;size:100" json:"contact_email"`
    Status               string    `gorm:"column:status;size:1;default:'A';not null" json:"status"`
    UserCreated          string    `gorm:"column:user_created;size:50;not null" json:"user_created"`
    DateCreated          time.Time `gorm:"column:date_created;autoCreateTime;not null" json:"date_created"`
    UserUpdated          string    `gorm:"column:user_updated;size:50" json:"user_updated"`
    DateUpdated          time.Time `gorm:"column:date_updated;autoUpdateTime;not null" json:"date_updated"`

    BusinessUnit BusinessUnit `gorm:"foreignKey:BusinessUnitID;references:ID" json:"business_unit,omitempty"`
}

func (SapCustomer) TableName() string {
    return "sap_customers"
}
