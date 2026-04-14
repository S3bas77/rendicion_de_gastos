package models

import "time"

type ExpenseDisbursement struct {
	ID                    uint       `gorm:"primaryKey;column:id"                         json:"id"`
	ExpenseRequestID      int        `gorm:"column:expense_request_id;index"              json:"expense_request_id"`
	ExpenseType           string     `gorm:"column:expense_type;type:varchar(20)"         json:"expense_type"`
	SubflowStateID        *int       `gorm:"column:subflow_state_id"                      json:"subflow_state_id,omitempty"`
	PaymentDocNumber      *string    `gorm:"column:payment_doc_number"                    json:"payment_doc_number,omitempty"`
	AccountingEntryNumber *string    `gorm:"column:accounting_entry_number"               json:"accounting_entry_number,omitempty"`
	SapDisbursementsDate  *time.Time `gorm:"column:sap_disbursements_date"                json:"sap_disbursements_date,omitempty"`
	BankPayment           bool       `gorm:"column:bank_payment;default:false"            json:"bank_payment"`
	BankPaymentDate       *time.Time `gorm:"column:bank_payment_date"                     json:"bank_payment_date,omitempty"`
	Canceled              *bool      `gorm:"column:canceled"                              json:"canceled,omitempty"`
	CancellationReason    *string    `gorm:"column:cancellation_reason"                   json:"cancellation_reason,omitempty"`
	UsuarioAsignadoID     *int       `gorm:"column:usuario_asignado_id"                   json:"usuario_asignado_id,omitempty"`
	Status                string     `gorm:"column:status;type:char(1);default:'A'"       json:"status"`

	// === ESTOS DOS CAMPOS SON LOS QUE TE FALTABAN CON ESE NOMBRE ===
	CreatedAt time.Time `gorm:"column:date_created;autoCreateTime"           json:"created_at"`
	UpdatedAt time.Time `gorm:"column:date_updated;autoUpdateTime"           json:"updated_at"`
}

func (ExpenseDisbursement) TableName() string { return "disbursements" }
