package models

import "time"

// Project representa la entidad de proyectos extraída del JSON de Service Layer
type SyncProject struct {
	Code                       string     `gorm:"column:code;size:30;primaryKey;not null"`
	Name                       *string    `gorm:"column:name;size:500"`
	ValidFrom                  *time.Time `gorm:"column:valid_from"`
	ValidTo                    *time.Time `gorm:"column:valid_to"`
	Active                     *string    `gorm:"column:active;size:10"`
	UReembol                   *string    `gorm:"column:u_reembol;size:5"`
	UFactur                    *string    `gorm:"column:u_factur;size:5"`
	UMonedaTarifa              *string    `gorm:"column:u_moneda_tarifa;size:10"`
	UTarPlana                  *float32   `gorm:"column:u_tar_plana"`
	UIdioma                    *string    `gorm:"column:u_idioma;size:10"`
	UY                         *string    `gorm:"column:u_y;size:10"`
	UMontoFijo                 *float32   `gorm:"column:u_monto_fijo"`
	UComentarios               *string    `gorm:"column:u_comentarios;type:text"`
	UEstado                    *int16     `gorm:"column:u_estado"`
	UClienCode                 *string    `gorm:"column:u_clien_code;size:50"`
	UClienNom                  *string    `gorm:"column:u_clien_nom;size:255"`
	UFormaCobro                *string    `gorm:"column:u_forma_cobro;size:50"`
	UFechaCreacionP            *time.Time `gorm:"column:u_fecha_creacion_p"`
	UAreaProyecto              *string    `gorm:"column:u_area_proyecto;size:100"`
	UAbogadoEncargado          *string    `gorm:"column:u_abogado_encargado;size:100"`
	UTarifa                    *float32   `gorm:"column:u_tarifa"`
	UHorasRetainer             *float32   `gorm:"column:u_horas_retainer"`
	URegional                  *string    `gorm:"column:u_regional;size:50"`
	UEmbaidtm                  *string    `gorm:"column:u_embaidtm;size:20"`
	UGastoReembolsable         *string    `gorm:"column:u_gasto_reembolsable;size:20"`
	UIncluyeIVA                *string    `gorm:"column:u_incluye_iva;size:5"`
	UMonedaProyecto            *string    `gorm:"column:u_moneda_proyecto;size:10"`
	USocResponsable            *string    `gorm:"column:u_soc_responsable;size:100"`
	UTipoHonorario             *string    `gorm:"column:u_tipo_honorario;size:50"`
	UCodAnterior               *int32     `gorm:"column:u_cod_anterior"`
	USucursal                  *string    `gorm:"column:u_sucursal;size:50"`
	ID                         *string    `gorm:"column:id;size:100"`
	DisplayName                *string    `gorm:"column:display_name;size:255"`
	InternalCode               *string    `gorm:"column:internal_code;size:50"`
	PrimaryExternalCode        *string    `gorm:"column:primary_external_code;size:50"`
	SecondaryExternalCode      *string    `gorm:"column:secondary_external_code;size:50"`
	Expedient                  *string    `gorm:"column:expedient;size:100"`
	CaseNumber                 *string    `gorm:"column:case_number;size:50"`
	CreatedAt                  *time.Time `gorm:"column:created_at"`
	UpdatedAt                  *time.Time `gorm:"column:updated_at"`
	ClosedDate                 *time.Time `gorm:"column:closed_date;type:date"`
	FinishedDate               *time.Time `gorm:"column:finished_date;type:date"`
	Notes                      *string    `gorm:"column:notes;type:text"`
	Status                     *int16     `gorm:"column:status"`
	StatusMarking              *string    `gorm:"column:status_marking;size:20"`
	IsBillable                 *bool      `gorm:"column:is_billable"`
	Billable                   *int16     `gorm:"column:billable"`
	WithIVA                    *bool      `gorm:"column:with_iva"`
	FixRateValue               *float32   `gorm:"column:fix_rate_value"`
	HourLimit                  *float32   `gorm:"column:hour_limit"`
	LimitAlert                 *int16     `gorm:"column:limit_alert"`
	PartialCharges             *int16     `gorm:"column:partial_charges"`
	DiscountAmount             *float32   `gorm:"column:discount_amount"`
	DiscountPercent            *float32   `gorm:"column:discount_percent"`
	ApplyProcedures            *string    `gorm:"column:apply_procedures;size:50"`
	Processing                 *bool      `gorm:"column:processing"`
	Confidential               *bool      `gorm:"column:confidential"`
	BusinessCustomerCode       *string    `gorm:"column:business_customer_code;size:50"`
	EnableBusinessAllowedUsers *int16     `gorm:"column:enable_business_allowed_users"`
	IDBusinessUnits            *int32     `gorm:"column:id_business_units"`
	SyncUpdatedAt              time.Time  `gorm:"column:sync_updated_at;autoUpdateTime;not null"`
	ResponsibleID              *int32     `gorm:"column:responsible_id"`
	ResponsibleUsername        *string    `gorm:"column:responsible_username;size:255"`
	ResponsibleEmail           *string    `gorm:"column:responsible_email;size:255"`
	ResponsibleFullname        *string    `gorm:"column:responsible_fullname;size:255"`
	ResponsibleShortname       *string    `gorm:"column:responsible_shortname;size:100"`
	ResponsibleLocale          *string    `gorm:"column:responsible_locale;size:10"`
	ResponsibleUserType        *int16     `gorm:"column:responsible_user_type"`
	ResponsibleSuperAdmin      *bool      `gorm:"column:responsible_super_admin"`
	ResponsibleEnabled         *bool      `gorm:"column:responsible_enabled"`
	ResponsibleCreatedAt       *time.Time `gorm:"column:responsible_created_at"`
	ResponsibleUpdatedAt       *time.Time `gorm:"column:responsible_updated_at"`
	ResponsibleDaysAllow       *int16     `gorm:"column:responsible_days_allow"`
	CustomerID                 *int32     `gorm:"column:customer_id"`
	CustomerName               *string    `gorm:"column:customer_name;size:255"`
	CustomerPrimaryCode        *string    `gorm:"column:customer_primary_code;size:50"`
	CustomerCompanyID          *int32     `gorm:"column:customer_company_id"`
	CustomerCompanyName        *string    `gorm:"column:customer_company_name;size:255"`
	PracticeAreaID             *int32     `gorm:"column:practice_area_id"`
	PracticeAreaCode           *string    `gorm:"column:practice_area_code;size:50"`
	PracticeAreaName           *string    `gorm:"column:practice_area_name;size:255"`
	IdSubareaTM                *string    `gorm:"column:id_subarea_tm"`
	SubareaDescription         *string    `gorm:"column:subarea_description"`
}

// TableName over-ride
func (SyncProject) TableName() string {
	return "sync_proyectos"
}
