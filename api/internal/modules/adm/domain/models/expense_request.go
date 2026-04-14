package models

import (
	rendicion "GoTest/internal/modules/gastos/domain/models"
	mastersmodels "GoTest/internal/modules/masters/domain/models"
	"time"
)

type ExpenseRequest struct {
	ID int `gorm:"primaryKey;column:id" json:"id"`

	BusinessUnitID int          `gorm:"column:business_unit_id" json:"business_unit_id" validate:"required"`
	BusinessUnit   BusinessUnit `gorm:"foreignKey:BusinessUnitID;references:ID" json:"business_unit"`

	// ⚠️ Cambiado a *uint para empatar con ID uint del modelo de cuenta
	BusinessUnitBankAccountID *uint                                  `gorm:"column:bank_account_id" json:"bank_account_id"`
	BusinessUnitBankAccount   *mastersmodels.BusinessUnitBankAccount `gorm:"foreignKey:BusinessUnitBankAccountID" json:"bank_account_business"`

	RegisterDate  *time.Time `gorm:"column:register_date" json:"register_date"`
	RequestNumber string     `gorm:"column:request_number" json:"request_number" validate:"required"`

	JBPMProcessId     *int    `gorm:"column:jbpm_process_id" json:"jbpm_process_id"`
	JBPMTaskId        *int    `gorm:"column:jbpm_task_id" json:"jbpm_task_id"`
	TaskName          string  `gorm:"column:task_name;type:varchar(500)" json:"task_name"`
	FlowState         *string `gorm:"column:flow_state" json:"flow_state"`
	JBPMDefinitionId  *string `gorm:"column:jbpm_definition_id" json:"jbpm_definition_id"`
	JBPMContainerId   *string `gorm:"column:jbpm_container_id" json:"jbpm_container_id"`
	JBPMInstanceState *string `gorm:"column:jbpm_instance_state" json:"jbpm_instance_state"`

	RequestStatusID *uint                        `gorm:"column:request_status_id" json:"request_status_id"`
	RequestStatus   *mastersmodels.StatusRequest `gorm:"foreignKey:RequestStatusID;references:ID" json:"request_status,omitempty" swaggerignore:"true"`

	GroupID *int   `gorm:"column:group_id" json:"group_id" validate:"required"`
	Group   *Grupo `gorm:"foreignKey:GroupID;references:ID" json:"group,omitempty" swaggerignore:"true"`

	EmployeeID int                     `gorm:"column:employee_id" json:"employee_id" validate:"required"`
	Employee   *mastersmodels.Employee `gorm:"foreignKey:EmployeeID;references:ID" json:"employee,omitempty" swaggerignore:"true"`

	BusinessPartnersID      string  `gorm:"column:business_partners_id" json:"business_partners_id" validate:"required"`
	BusinessPartnersAccount *string `gorm:"column:business_partners_account" json:"business_partners_account"`

	Amount         float64       `gorm:"column:amount" json:"amount" validate:"required,gt=0"`
	CurrencyTypeID int           `gorm:"column:currency_type_id" json:"currency_type_id" validate:"required"`
	CurrencyType   *CurrencyType `gorm:"foreignKey:CurrencyTypeID;references:ID" json:"currency_type,omitempty"`

	PaymentTypeID int          `gorm:"column:payment_type_id" json:"payment_type_id" validate:"required"`
	PaymentType   *PaymentType `gorm:"foreignKey:PaymentTypeID;references:ID" json:"payment_type,omitempty" swaggerignore:"true"`

	RequestTypeID int          `gorm:"column:request_type_id" json:"request_type_id" validate:"required"`
	RequestType   *RequestType `gorm:"foreignKey:RequestTypeID;references:ID" json:"request_type,omitempty"`

	ExpenseType string `gorm:"column:expense_type" json:"expense_type"`

	RenditionDate *time.Time `gorm:"column:rendition_date" json:"rendition_date"`
	DueDate       *time.Time `gorm:"column:due_date" json:"due_date"`
	PriorityID    int        `gorm:"column:priority_id" json:"priority_id" validate:"required"`
	Priority      *Priority  `gorm:"foreignKey:PriorityID;references:ID" json:"priority,omitempty"`

	Title       *string `gorm:"column:title" json:"title"`
	Description *string `gorm:"column:description" json:"description"`

	ClientID *int                       `gorm:"column:client_id" json:"client_id"`
	Client   *mastersmodels.SapCustomer `gorm:"foreignKey:ClientID;references:ID" json:"client,omitempty"`

	RequestingClientID *int              `gorm:"column:requesting_client_id" json:"requesting_client_id"`
	RequestingClient   *RequestingClient `gorm:"foreignKey:RequestingClientID;references:ID" json:"requesting_client,omitempty"`

	ProjectID *int                   `gorm:"column:project_id" json:"project_id"`
	Project   *mastersmodels.Project `gorm:"foreignKey:ProjectID;references:ID" json:"project,omitempty"`

	PracticalAreaID *int                         `gorm:"column:practical_area_id" json:"practical_area_id"`
	PracticalArea   *mastersmodels.PracticalArea `gorm:"foreignKey:PracticalAreaID;references:ID" json:"practical_area,omitempty"`

	SelectedAccount bool `gorm:"column:selected_account;default:false" json:"selected_account"`

	//ResponsibleProjectID *int `gorm:"column:responsible_project_id" json:"responsible_project_id"`

	Status      string    `gorm:"column:status;default:A" json:"status" validate:"oneof=A I"`
	UserCreated *string   `gorm:"column:user_created" json:"user_created"`
	DateCreated time.Time `gorm:"column:date_created;autoCreateTime" json:"date_created"`
	UserUpdated *string   `gorm:"column:user_updated" json:"user_updated"`
	DateUpdated time.Time `gorm:"column:date_updated;autoUpdateTime" json:"date_updated"`
	IsException bool      `gorm:"column:is_exception" json:"is_exception"`

	// Relaciones
	UsuarioOwnerID uint    `gorm:"column:usuario_owner_id;constraint:OnDelete:CASCADE" json:"usuario_owner_id" validate:"required"`
	UsuarioOwner   Usuario `gorm:"foreignKey:UsuarioOwnerID;references:ID" json:"usuario_owner"`

	UsuarioAsignadoID uint    `gorm:"column:usuario_asignado_id;constraint:OnDelete:CASCADE" json:"usuario_asignado_id" validate:"required"`
	UsuarioAsignado   Usuario `gorm:"foreignKey:UsuarioAsignadoID;references:ID" json:"usuario_asignado"`

	//ExpenseDisbursement *mastersmodels.ExpenseDisbursement `gorm:"foreignKey:ExpenseRequestID;references:ID" json:"desembolso,omitempty"`

	Disbursement *Disbursement `gorm:"foreignKey:ExpenseRequestID;references:ID" json:"desembolso,omitempty"`

	//Relaciones

	ExpenseRequestEvent  *ExpenseRequestEvents   `gorm:"-"`
	ExpenseRequestEvents []*ExpenseRequestEvents `gorm:"foreignKey:RequestNumber;references:RequestNumber" json:"ExpenseRequestEvents,omitempty"`
	// SapCustomer          *mastersmodels.SapCustomer `gorm:"-"`
	IsReembolso       bool                         `gorm:"column:is_reembolso;default:false" json:"is_reembolso"`
	RendicionCabecera *rendicion.RendicionCabecera `gorm:"foreignKey:RequestNumber;references:RequestNumber" json:"rendicion_cabecera,omitempty"`
	NroAsientoSAP     *string                      `gorm:"column:nro_asiento_sap" json:"nro_asiento_sap"`
	NroPagoSAP     *string                      `gorm:"column:nro_pago_sap" json:"nro_pago_sap"`
	FCreateSAP        *time.Time                   `gorm:"column:f_create_sap" json:"f_create_sap"`
	Beneficiary       *BeneficiaryDTO              `gorm:"-" json:"beneficiary,omitempty"`

	Totals *RequestTotals `json:"totals,omitempty" gorm:"-"`
}

func (ExpenseRequest) TableName() string {
	return "expense_requests"
}

type RequestingClient struct {
	ID                   int    `gorm:"primaryKey;column:id" json:"id"`
	ClientProjectID      int    `gorm:"column:client_project_id;not null" json:"client_project_id"`
	RequestingClientName string `gorm:"column:requesting_client_name;size:100;not null" json:"requesting_client_name"`
	Status               string `gorm:"column:status;type:char(1);default:'A';not null" json:"status"`
}

type BeneficiaryDTO struct {
	Type              string `json:"type"` // "EMPLOYEE" | "CLIENT"
	Code              string `json:"code"`
	Name              string `json:"name"`
	Nit               string `json:"nit,omitempty"`
	BankName          string `json:"bank_name,omitempty"`
	BankAccount       string `json:"bank_account,omitempty"`
	AssociatedAccount string `json:"associated_account,omitempty"`
}

func (RequestingClient) TableName() string {
	return "requesting_clients"
}
