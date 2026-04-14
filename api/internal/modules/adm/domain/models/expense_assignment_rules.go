package models

import (
	"time"
)

type ExpenseAssignmentRule struct {
	ID                   int     `gorm:"primaryKey;column:id" json:"id"`
	TaskName             string  `gorm:"column:task_name" json:"task_name" validate:"required,max=255"` // Validación de longitud
	GroupID              int     `gorm:"column:group_id" json:"group_id" validate:"required"`           // Validación de campo obligatorio
	UserAssignmentsTable *string `gorm:"column:user_assignments_table" json:"user_assignments_table"`

	FlowState    string `gorm:"column:flow_state" json:"flow_state"`
	DeadlineDays int    `gorm:"column:deadline_days" json:"deadline_days"`

	Status      string    `gorm:"column:status;default:A" json:"status" validate:"required,oneof=A I"` // A o I (activo o inactivo)
	UserCreated *string   `gorm:"column:user_created" json:"user_created"`
	DateCreated time.Time `gorm:"column:date_created;autoCreateTime" json:"date_created"`
	UserUpdated *string   `gorm:"column:user_updated" json:"user_updated"`
	DateUpdated time.Time `gorm:"column:date_updated;autoUpdateTime" json:"date_updated"`

	// Relaciones
	Group        Grupo `gorm:"foreignKey:GroupID;references:ID" json:"group,omitempty"`
	KeepAssignee bool  `gorm:"column:keep_assignee" json:"keep_assignee"` // Campo no mapeado a la base de datos
}

func (ExpenseAssignmentRule) TableName() string {
	return "expense_assignment_rules" // Define el nombre de la tabla en la base de datos
}
