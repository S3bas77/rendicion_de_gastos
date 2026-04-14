package models

import "time"

// ExpenseRenditionDetail representa la tabla "expense_rendition_detail" en la base de datos.
type ExpenseRenditionDetail struct {
	ID                 int       `gorm:"column:id;primaryKey;autoIncrement" json:"id" db:"id"`
	ExpenseRenditionID int       `gorm:"column:expense_rendition_id;not null;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"expense_rendition_id" db:"expense_rendition_id"`
	LineNumber         int       `gorm:"column:line_number" json:"line_number" db:"line_number"`
	SupportType        string    `gorm:"column:support_type;type:varchar(20);not null" json:"support_type" db:"support_type"`
	InvoiceDate        time.Time `gorm:"column:invoice_date;not null" json:"invoice_date" db:"invoice_date"`
	ExpenseAccount     *string   `gorm:"column:expense_account;type:varchar(20)" json:"expense_account,omitempty" db:"expense_account"`
	Concept            *string   `gorm:"column:concept;type:text" json:"concept,omitempty" db:"concept"`
	Provider           *string   `gorm:"column:provider;type:varchar(100)" json:"provider,omitempty" db:"provider"`
	NIT                *string   `gorm:"column:nit;type:varchar(20)" json:"nit,omitempty" db:"nit"`
	InvoiceNumber      *string   `gorm:"column:invoice_number;type:varchar(50)" json:"invoice_number,omitempty" db:"invoice_number"`
	Amount             float64   `gorm:"column:amount;type:numeric(10,2);not null" json:"amount" db:"amount"`
	UserCreated        *string   `gorm:"column:user_created;type:varchar(50)" json:"user_created,omitempty" db:"user_created"`
	DateCreated        time.Time `gorm:"column:date_created;autoCreateTime" json:"date_created" db:"date_created"`
	UserUpdated        *string   `gorm:"column:user_updated;type:varchar(50)" json:"user_updated,omitempty" db:"user_updated"`
	DateUpdated        time.Time `gorm:"column:date_updated;autoUpdateTime" json:"date_updated" db:"date_updated"`
}

func (ExpenseRenditionDetail) TableName() string {
	return "expense_rendition_detail"
}
