package dto

import "time"

type ExpenseRequestDto struct {
	ID                      int           `json:"id"`
	BusinessUnitID          int           `json:"business_unit_id"`
	RegisterDate            time.Time     `json:"register_date"`
	RequestNumber           string        `json:"request_number"`
	JBPMProcessId           int           `json:"jbpm_process_id"`
	JBPMTaskId              int           `json:"jbpm_task_id"`
	JBPMDefinitionId        string        `json:"jbpm_definition_id"`
	JBPMContainerId         string        `json:"jbpm_container_id"`
	RequestStatusID         int           `json:"request_status_id"`
	GroupID                 int           `json:"group_id"`
	EmployeeID              int           `json:"employee_id"`
	BusinessPartnersID      int           `json:"business_partners_id"`
	BusinessPartnersAccount string        `json:"business_partenrs_account"`
	Amount                  float64       `json:"amount"`
	CurrencyType            string        `json:"currency_type"`
	PaymentTypeID           int           `json:"payment_type_id"`
	RequestTypeID           int           `json:"request_type_id"`
	ExpenseType             string        `json:"expense_type"`
	RenditionDate           time.Time     `json:"rendition_date"`
	DueDate                 time.Time     `json:"due_date"`
	Priority                string        `json:"priority"`
	Title                   string        `json:"title"`
	Description             string        `json:"description"`
	ClientID                int           `json:"client_id"`
	ProjectID               int           `json:"project_id"`
	PracticalAreaID         int           `json:"practical_area_id"`
	Owner                   string        `json:"owner"`
	AsignedTo               string        `json:"asigned_to"`
	Status                  string        `json:"status"`
	UserCreated             string        `json:"user_created"`
	Attachments             []interface{} `json:"attachments"`
}
