package models

import "time"

type ExpenseRequestLog struct {
	ID               uint      `gorm:"primaryKey"`
	ExpenseRequestID uint      `gorm:"not null"`
	EventType        string    `gorm:"type:varchar(50)"`
	Message          string    `gorm:"type:text"`
	Context          string    `gorm:"type:jsonb"` // Puede usar map[string]interface{} también
	CreatedAt        time.Time `gorm:"autoCreateTime"`
	CreatedBy        string    `gorm:"type:varchar(50)"`
}

func (ExpenseRequestLog) TableName() string {
	return "expense_request_logs"
}
