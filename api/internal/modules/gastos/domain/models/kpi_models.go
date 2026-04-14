package models

type Params struct {
	UsuarioID  *int     `json:"usuario_id"`            // null = todos
	FlowStates []string `json:"flow_states,omitempty"` // estados etapa aprobación
}

type Item struct {
	UsuarioAsignadoID         int     `json:"usuario_asignado_id"`
	ExpenseType               string  `json:"expense_type"`
	Pendientes                int     `json:"pendientes"`
	EnPlazo                   int     `json:"en_plazo"`
	Vencidos                  int     `json:"vencidos"`
	Rechazadas                int     `json:"rechazadas"`
	CumplimientoAprobacionPct float64 `json:"cumplimiento_aprobacion_pct"`
}
