package models

import "time"

type ExpenseRequestExecution struct {
	ID                 uint `gorm:"primaryKey"`
	ExpenseRequestID   uint `gorm:"not null"`
	ScheduledAt        *time.Time
	ExecutedAt         *time.Time
	ExecutionType      string    `gorm:"type:varchar(20);default:manual"`    // manual | programada
	ExecutionStatus    string    `gorm:"type:varchar(30);default:pendiente"` // pendiente | en_proceso | exitoso | error
	AttemptNumber      int       `gorm:"default:1"`
	ResponseSAP        string    `gorm:"type:text"`
	TransactionCodeSAP string    `gorm:"type:varchar(100)"`
	Registered         bool      `gorm:"default:false"`
	CreatedBy          string    `gorm:"type:varchar(50)"`
	CreatedAt          time.Time `gorm:"autoCreateTime"`
	UpdatedAt          time.Time `gorm:"autoUpdateTime"`
}

func (ExpenseRequestExecution) TableName() string {
	return "expense_request_executions"
}
