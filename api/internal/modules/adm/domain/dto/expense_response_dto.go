package dto

import "time"

type ExpenseResponseDto struct {
	ID              int        `json:"id"`
	RequestNumber   string     `json:"request_number"`
	RegisterDate    *time.Time `json:"register_date"`
	BusinessPartner string     `json:"business_partner"`
	NameProject     string     `json:"name_project,omitempty"`
	CodeProject     string     `json:"code_project,omitempty"`
	Title           string     `json:"title"`
	Amount          *float64   `json:"amount"`
	Priority        string     `json:"priority"`
	Owner           string     `json:"owner"`
	AsignedTo       string     `json:"asigned_to"`
	RequestStatus   string     `json:"status"`
	Expense_type    string     `json:"expense_type"`
	TaskId          int        `json:"task_id,omitempty"`
	RequestStatusID uint        `json:"request_status_id,omitempty"`
}
