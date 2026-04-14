package models

import "time"

type ExpenseRequestModification struct {
	ID               uint      `gorm:"primaryKey"`
	ExpenseRequestID uint      `gorm:"not null"`
	ModifiedBy       string    `gorm:"type:varchar(50);not null"`
	ModifiedAt       time.Time `gorm:"autoCreateTime"`
	FieldModified    string    `gorm:"type:text;not null"`
	PreviousValue    string    `gorm:"type:text"`
	NewValue         string    `gorm:"type:text"`
	Comment          string    `gorm:"type:text"`
	CreatedBy        string    `gorm:"type:varchar(50)"`
	CreatedAt        time.Time `gorm:"autoCreateTime"`
	UpdatedAt        time.Time `gorm:"autoUpdateTime"`
}

func (ExpenseRequestModification) TableName() string {
	return "expense_request_modifications"
}
