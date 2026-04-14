package models

import "time"

type Priority struct {
	ID    int     `gorm:"primaryKey;column:id" json:"id"`
	Level *string `gorm:"column:level" json:"level"`
}

func (Priority) TableName() string {
	return "priority"
}

type BusinessUnit struct {
	ID          int       `gorm:"primaryKey;column:id" json:"id"`
	SerieSAP    string    `gorm:"column:serie_sap;not null" json:"serie_sap"`
	CompanyName string    `gorm:"column:company_name" json:"company_name"`
	BranchID    int       `gorm:"column:branch_id" json:"branch_id"`
	CompanyDB   string    `gorm:"column:company_db" json:"company_db"`
	UserName    string    `gorm:"column:user_name" json:"user_name"`
	Password    string    `gorm:"column:password" json:"password"`
	EndPoint    string    `gorm:"column:end_point" json:"end_point"`
	Status      string    `gorm:"column:status;default:A" json:"status"`
	UserCreated *string   `gorm:"column:user_created" json:"user_created"`
	DateCreated time.Time `gorm:"column:date_created;autoCreateTime" json:"date_created"`
	UserUpdated *string   `gorm:"column:user_updated" json:"user_updated"`
	DateUpdated time.Time `gorm:"column:date_updated;autoUpdateTime" json:"date_updated"`
}

func (BusinessUnit) TableName() string {
	return "business_units"

}

type CurrencyType struct {
	ID          int       `gorm:"primaryKey;column:id" json:"id"`
	CurrCode    string    `gorm:"column:curr_code" json:"curr_code"`
	CurrName    string    `gorm:"column:curr_name" json:"curr_name"`
	Status      string    `gorm:"column:status;default:A" json:"status"`
	UserCreated *string   `gorm:"column:user_created" json:"user_created"`
	DateCreated time.Time `gorm:"column:date_created;autoCreateTime" json:"date_created"`
	UserUpdated *string   `gorm:"column:user_updated" json:"user_updated"`
	DateUpdated time.Time `gorm:"column:date_updated;autoUpdateTime" json:"date_updated"`
}

func (CurrencyType) TableName() string {
	return "currency_type"
}

type RequestType struct {
	ID          int       `gorm:"primaryKey;column:id" json:"id"`
	Name        *string   `gorm:"column:name" json:"name"`
	Description *string   `gorm:"column:description" json:"description"`
	Status      *string   `gorm:"column:status" json:"status"`
	UserCreated *string   `gorm:"column:user_created" json:"user_created"`
	DateCreated time.Time `gorm:"column:date_created;autoCreateTime" json:"date_created"`
	UserUpdated *string   `gorm:"column:user_updated" json:"user_updated"`
	DateUpdated time.Time `gorm:"column:date_updated;autoUpdateTime" json:"date_updated"`
}

func (RequestType) TableName() string {
	return "request_type"
}

type PaymentType struct {
	ID          int       `gorm:"primaryKey;column:id" json:"id"`
	SapCode     string    `gorm:"column:sap_code" json:"sap_code"`
	Name        string    `gorm:"column:name" json:"name"`
	Description *string   `gorm:"column:description" json:"description"`
	Status      *string   `gorm:"column:status" json:"status"`
	UserCreated *string   `gorm:"column:user_created" json:"user_created"`
	DateCreated time.Time `gorm:"column:date_created;autoCreateTime" json:"date_created"`
	UserUpdated *string   `gorm:"column:user_updated" json:"user_updated"`
	DateUpdated time.Time `gorm:"column:date_updated;autoUpdateTime" json:"date_updated"`
}

func (PaymentType) TableName() string {
	return "payment_type"

}
