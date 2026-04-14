package models

import "time"

type Employee struct {
	ID                   int        `gorm:"primaryKey;column:id" json:"id"`
	BusinessUnitID       *int       `gorm:"column:business_unit_id" json:"business_unit_id"`
	EmployeeSAPCode      string     `gorm:"column:employee_sap_code;size:50;unique;not null" json:"employee_sap_code"`
	EmployeeTMCode       *string    `gorm:"column:employee_tm_code;size:50;unique" json:"employee_tm_code"`
	FirstName            string     `gorm:"column:first_name;size:100" json:"first_name"`
	LastName             string     `gorm:"column:last_name;size:100" json:"last_name"`
	FullName             string     `gorm:"column:full_name;size:200" json:"full_name"`
	RegionalID           *int       `gorm:"column:regional_id" json:"regional_id"`
	BusinessType         *string    `gorm:"column:business_type;size:10" json:"business_type"`
	BusinessPartnersType *string    `gorm:"column:business_parterns_type;size:10" json:"business_parterns_type"`
	IdentificationNumber *string    `gorm:"column:identification_number;size:20" json:"identification_number"`
	Mail                 *string    `gorm:"column:mail;size:30" json:"mail"`
	PhoneNumber          *string    `gorm:"column:phone_number;size:15" json:"phone_number"`
	Cellular             *string    `gorm:"column:cellular;size:10" json:"cellular"`
	BankName             *string    `gorm:"column:bank_name" json:"bank_name"`
	BankAccount          *string    `gorm:"column:bank_account;size:20" json:"bank_account"`
	AssociatedAccount    string     `gorm:"column:associated_account;size:20;not null" json:"associated_account"`
	CfgExpenseLimit      *int       `gorm:"column:cfg_expense_limit;default:0" json:"cfg_expense_limit"`
	CfgLimitDateReport   *time.Time `gorm:"column:cfg_limit_date_report" json:"cfg_limit_date_report"`
	SLA                  *int       `gorm:"column:sla;default:0" json:"sla"`
	Currency             *string    `gorm:"column:currency;size:10" json:"currency"`
	DeptoID              *int       `gorm:"column:depto_id" json:"depto_id"`
	PositionID           *int       `gorm:"column:position_id" json:"position_id"`
	Status               string     `gorm:"column:status;size:1;default:'A';not null" json:"status"`
	UserCreated          string     `gorm:"column:user_created;size:50;not null" json:"user_created"`
	DateCreated          time.Time  `gorm:"column:date_created;autoCreateTime;not null" json:"date_created"`
	UserUpdated          *string    `gorm:"column:user_updated;size:50" json:"user_updated"`
	DateUpdated          time.Time  `gorm:"column:date_updated;autoUpdateTime;not null" json:"date_updated"`

	ManagerID    *uint        `json:"manager_id"`
	Manager      *Employee    `gorm:"foreignKey:ManagerID" json:"manager"`
	BusinessUnit BusinessUnit `gorm:"foreignKey:BusinessUnitID;references:ID" json:"business_unit,omitempty"`
	CfgDiaMesRendition   int       `gorm:"column:cfg_dia_mes_rendition;default:0" json:"cfg_dia_mes_rendition"`
}

func (Employee) TableName() string {
	return "employees"
}
