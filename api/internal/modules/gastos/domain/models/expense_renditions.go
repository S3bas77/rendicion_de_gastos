package models

import (
	"time"
)

// ExpenseRendition representa la tabla "expense_renditions" en la base de datos.
type ExpenseRendition struct {
	ID               int       `gorm:"column:id;primaryKey;autoIncrement" json:"id" db:"id"`
	RequestNumberID  string    `gorm:"column:request_number_id;type:varchar(50);not null;references:expense_requests(request_number);constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"request_number_id" db:"request_number_id"`
	RenditionNumber  string    `gorm:"column:rendition_number;type:varchar(50);not null;unique" json:"rendition_number" db:"rendition_number"`
	PresentationDate time.Time `gorm:"column:presentation_date;not null" json:"presentation_date" db:"presentation_date"`
	TotalAdvance     float64   `gorm:"column:total_advance;type:numeric(10,2);not null" json:"total_advance" db:"total_advance"`
	TotalAmount      float64   `gorm:"column:total_amount;type:numeric(10,2);not null" json:"total_amount" db:"total_amount"`
	Balance          float64   `gorm:"column:balance;type:numeric(10,2);not null" json:"balance" db:"balance"`
	Status           string    `gorm:"column:status;type:varchar(20);not null;default:'Pendiente'" json:"status" db:"status"`
	UserCreated      *string   `gorm:"column:user_created;type:varchar(50)" json:"user_created,omitempty" db:"user_created"`
	DateCreated      time.Time `gorm:"column:date_created;autoCreateTime" json:"date_created" db:"date_created"`
	UserUpdated      *string   `gorm:"column:user_updated;type:varchar(50)" json:"user_updated,omitempty" db:"user_updated"`
	DateUpdated      time.Time `gorm:"column:date_updated;autoUpdateTime" json:"date_updated" db:"date_updated"`
}

func (ExpenseRendition) TableName() string {
	return "expense_renditions"
}
