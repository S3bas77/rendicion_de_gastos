package models

type RendicionParams struct {
	UsuarioID *int    `json:"usuario_id"`
	Hoy       *string `json:"hoy,omitempty"`
	Desde     *string `json:"desde,omitempty"`
	Hasta     *string `json:"hasta,omitempty"`
}

type RendicionItem struct {
	KPIPct             float64 `json:"kpi_pct"                     gorm:"column:kpi_pct"`
	KPIClientePct      float64 `json:"kpi_cliente_pct"             gorm:"column:kpi_cliente_pct"`
	MontoPendiente     float64 `json:"monto_pendiente"             gorm:"column:monto_pendiente"`
	ReembolsoPendiente float64 `json:"reembolso_pendiente"         gorm:"column:reembolso_pendiente"`

	KPIReembolsoPendienteOwner float64 `json:"kpi_reembolso_pendiente_owner" gorm:"column:kpi_reembolso_pendiente_owner"`

	Pendientes              int     `json:"pendientes"                  gorm:"column:pendientes"`
	EnPlazo                 int     `json:"en_plazo"                    gorm:"column:en_plazo"`
	Vencidos                int     `json:"vencidos"                    gorm:"column:vencidos"`
	Rechazados              int     `json:"rechazados"                  gorm:"column:rechazados"`
	CntReembolsoPendiente   int     `json:"cnt_reembolso_pendiente"     gorm:"column:cnt_reembolso_pendiente"`
	MaxVencidaRequestNumber string  `json:"max_vencida_request_number"  gorm:"column:max_vencida_request_number"`
	MaxVencidaTaskName      string  `json:"max_vencida_task_name"       gorm:"column:max_vencida_task_name"`
	MaxVencidaDeadline      *string `json:"max_vencida_deadline"        gorm:"column:max_vencida_deadline"`
	MaxVencidaDias          int     `json:"max_vencida_dias"            gorm:"column:max_vencida_dias"`
}
