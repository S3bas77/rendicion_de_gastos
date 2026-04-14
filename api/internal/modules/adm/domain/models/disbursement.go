package models

import (
	admModel "GoTest/internal/modules/masters/domain/models"
	"time"
)

type Disbursement struct {
	ID                    uint      `gorm:"column:id;primaryKey" json:"id"`
	ExpenseRequestID      int       `gorm:"column:expense_request_id;type:int4;unique" json:"expense_request_id"`
	ExpenseType           string    `gorm:"column:expense_type;type:varchar(100)" json:"expense_type,omitempty"`
	SubflowStateID        int       `gorm:"column:subflow_state_id;type:int4" json:"subflow_state_id"`
	PaymentDocNumber      string    `gorm:"column:payment_doc_number;type:text" json:"payment_doc_number,omitempty"`
	AccountingEntryNumber string    `gorm:"column:accounting_entry_number;type:text" json:"accounting_entry_number,omitempty"`
	SapDisbursementsDate  time.Time `gorm:"column:sap_disbursements_date;type:timestamptz" json:"sap_disbursements_date,omitempty"`
	BankPayment           bool      `gorm:"column:bank_payment;type:bool;default:false;not null" json:"bank_payment"`
	BankPaymentDate       time.Time `gorm:"column:bank_payment_date;type:timestamptz" json:"bank_payment_date,omitempty"`
	Canceled              bool      `gorm:"column:canceled;type:bool;default:false" json:"canceled"`
	CancellationReason    string    `gorm:"column:cancellation_reason;type:text" json:"cancellation_reason,omitempty"`
	Status                string    `gorm:"column:status;type:char(1);default:'A';not null" json:"status"`
	UserCreated           string    `gorm:"column:user_created;type:varchar(50)" json:"user_created,omitempty"`
	DateCreated           time.Time `gorm:"column:date_created;type:timestamptz;default:CURRENT_TIMESTAMP;not null" json:"date_created"`
	UserUpdated           string    `gorm:"column:user_updated;type:varchar(50)" json:"user_updated,omitempty"`
	DateUpdated           time.Time `gorm:"column:date_updated;type:timestamptz;default:CURRENT_TIMESTAMP;not null" json:"date_updated"`

	// Nueva columnas añadidas
	BankName              string  `gorm:"column:bank_name;type:varchar(100);null" json:"bank_name,omitempty"`
	Amount                float64 `gorm:"column:amount;type:numeric(15,2);null" json:"amount,omitempty"`
	AccountNumber         string  `gorm:"column:account_number;type:varchar(50);null" json:"account_number,omitempty"`
	SerieSap              string  `gorm:"column:serie_sap;type:numeric(5);null" json:"serie_sap,omitempty"`
	AssociatedAccountCode string  `gorm:"column:associated_account_code;type:varchar(50);null" json:"associated_account_code,omitempty"`
	CardCode              string  `gorm:"column:card_code;type:varchar(50);null" json:"card_code,omitempty"`
	DocCurrency           string  `gorm:"column:doc_currency;type:varchar(50);null" json:"doc_currency,omitempty"`
	ControlAccount        string  `gorm:"column:control_account;type:varchar(50);null" json:"control_account,omitempty"`
	PaymentMeans          string  `gorm:"column:payment_means;type:varchar(50);null" json:"payment_means,omitempty"`

	UsuarioAsignadoID uint    `gorm:"column:usuario_asignado_id;constraint:OnDelete:CASCADE" json:"usuario_asignado_id" validate:"required"`
	UsuarioAsignado   Usuario `gorm:"foreignKey:UsuarioAsignadoID;references:ID" json:"usuario_asignado"`

	// Relaciones con las tablas ExpenseRequest y SubflowState
	ExpenseRequest ExpenseRequest        `gorm:"foreignKey:ExpenseRequestID;references:id" json:"expense_request,omitempty"`
	SubflowState   admModel.SubflowState `gorm:"foreignKey:SubflowStateID;references:id" json:"subflow_state,omitempty"`
}

func (Disbursement) TableName() string {
	return "disbursements"
}
