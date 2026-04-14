// internal/modules/gastos/domain/models/totals.go
package models

type RequestTotals struct {
	RequestNumber   string  `json:"request_number"`
	Rendido         float64 `json:"rendido"`
	Diff            float64 `json:"diff"`
	SaldoARendir    float64 `json:"saldo_a_rendir"`
	Devuelto        float64 `json:"devuelto"`
	AReembolsar     float64 `json:"a_reembolsar"`
	ReembolsoPagado bool    `json:"reembolso_pagado"` // sólo para trazabilidad/depuración
	// Eliminado: DevolucionPagada
}
