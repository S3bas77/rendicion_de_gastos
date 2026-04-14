package models

import "time"

type OverduePayment struct {
	ID                        int        `gorm:"primaryKey;column:id" json:"id"`
	BusinessUnitID            *int       `gorm:"column:business_unit_id" json:"business_unit_id,omitempty"`
	SincronizacionID          *string    `gorm:"column:sincronizacion_id;size:50" json:"sincronizacion_id,omitempty"`
	SincronizacionDate        *time.Time `gorm:"column:sincronizacion_date" json:"sincronizacion_date,omitempty"`
	ClientCode                *string    `gorm:"column:client_code;size:50" json:"client_code,omitempty"`
	ClientName                *string    `gorm:"column:client_name;size:50" json:"client_name,omitempty"`
	MaxDayOverdue             *int       `gorm:"column:max_day_overdue" json:"max_day_overdue,omitempty"`
	TotalOverdueInvoiceAmount *float64   `gorm:"column:total_overdue_invoice_amount;type:numeric(10,2)" json:"total_overdue_invoice_amount,omitempty"`
	QtyOverdueInvoices        *int       `gorm:"column:qty_overdue_invoices" json:"qty_overdue_invoices,omitempty"`
	TotalOverdueExpenses      *float64   `gorm:"column:total_overdue_expenses;type:numeric(10,2)" json:"total_overdue_expenses,omitempty"`
	QtyOverdueExpenses        *int       `gorm:"column:qty_overdue_expenses" json:"qty_overdue_expenses,omitempty"`
	Status                    string     `gorm:"size:1;not null;default:'A'" json:"status"`
	UserCreated               *string    `gorm:"column:user_created;size:50" json:"user_created"`
	DateCreated               time.Time  `gorm:"column:date_created;autoCreateTime" json:"date_created"`
	UserUpdated               *string    `gorm:"column:user_updated;size:50" json:"user_updated"`
	DateUpdated               time.Time  `gorm:"column:date_updated;autoUpdateTime" json:"date_updated"`
}

// TableName sets the table name for OverduePayment
func (OverduePayment) TableName() string {
	return "overdue_payments"
}
