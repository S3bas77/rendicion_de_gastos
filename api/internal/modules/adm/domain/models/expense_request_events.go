package models

import (
	"time"
)

type ExpenseRequestEvents struct {
	ID               uint       `gorm:"column:id;primaryKey" json:"id"`
	RequestNumber    string     `gorm:"column:request_number;type:varchar(50)" json:"request_number"`
	RequestStatusId  int        `gorm:"column:request_status_id;not null" json:"request_status_id"`
	TaskId           int        `gorm:"column:task_id" json:"task_id"`
	TaskName         string     `gorm:"column:task_name;type:varchar(500)" json:"task_name"`
	Comment          string     `gorm:"column:comment" json:"comment"`
	ActionEvent      string     `gorm:"column:action_event;type:varchar(30)" json:"action_event"`
	FlowState        string     `gorm:"column:flow_state;type:varchar(100)" json:"flow_state,omitempty"`
	ComplianceStatus string     `gorm:"column:compliance_status;type:varchar(150)" json:"compliance_status,omitempty"`
	DeadlineStatus   time.Time  `gorm:"column:deadline_status;type:timestamptz" json:"deadline_status,omitempty"`
	CreatedDate      time.Time  `gorm:"column:created_date;not null;default:CURRENT_TIMESTAMP" json:"created_date"`
	StartDate        *time.Time `gorm:"column:start_date" json:"start_date,omitempty"`
	EndDate          *time.Time `gorm:"column:end_date" json:"end_date,omitempty"`

	// Nuevas columnas
	PlazoDias                  *string    `gorm:"column:plazo_dias" json:"plazo_dias,omitempty"`
	RegisterDatePresentationMB *time.Time `gorm:"column:register_date_presentation_mb" json:"register_date_presentation_mb,omitempty"`

	// Nuevas columnas que agregaste antes
	UsuarioAsignadoID int `gorm:"column:usuario_asignado_id;type:int4" json:"usuario_asignado_id,omitempty"`
	GroupId           int `gorm:"column:group_id;type:int4" json:"group_id,omitempty"`

	// Relaciones
	UsuarioAsignado Usuario `gorm:"foreignKey:UsuarioAsignadoID;references:ID" json:"usuario_asignado,omitempty"`
	Group           Grupo   `gorm:"foreignKey:GroupId;references:ID" json:"group,omitempty"`
}

func (ExpenseRequestEvents) TableName() string {
	return "expense_request_events"
}
