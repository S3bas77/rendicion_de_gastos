// internal/modules/gastos/infrastructure/repository/rendicion_kpi_repository.go
package repository

import (
	"context"
	"time"

	kpi "GoTest/internal/modules/gastos/domain/models"

	"gorm.io/gorm"
)

type RendicionKPIRepository struct{ db *gorm.DB }

func NewRendicionKPIRepository(db *gorm.DB) *RendicionKPIRepository {
	return &RendicionKPIRepository{db: db}
}

type row struct {
	KPIPct             float64 `gorm:"column:kpi_pct"`
	KPIClientePct      float64 `gorm:"column:kpi_cliente_pct"`
	MontoPendiente     float64 `gorm:"column:monto_pendiente"`
	ReembolsoPendiente float64 `gorm:"column:reembolso_pendiente"`

	ReembolsoPendienteOwner float64 `gorm:"column:reembolso_pendiente_owner"`

	Pendientes              int    `gorm:"column:pendientes"`
	EnPlazo                 int    `gorm:"column:en_plazo"`
	Vencidos                int    `gorm:"column:vencidos"`
	Rechazados              int    `gorm:"column:rechazados"`
	CntReembolsoPendiente   int    `gorm:"column:cnt_reembolso_pendiente"`
	MaxVencidaRequestNumber string `gorm:"column:max_vencida_request_number"`
	MaxVencidaTaskName      string `gorm:"column:max_vencida_task_name"`
	MaxVencidaDeadline      string `gorm:"column:max_vencida_deadline"`
	MaxVencidaDias          int    `gorm:"column:max_vencida_dias"`
}

func (r *RendicionKPIRepository) FetchRendicionKPIResumen(
	ctx context.Context,
	usuarioID *int,
	hoy *time.Time,
	desde *time.Time,
	hasta *time.Time,
	taskNamesCSV string,
) (kpi.RendicionItem, error) {

	const q = `
			SELECT
			CAST(kpi_pct                 AS double precision) AS kpi_pct,
			CAST(kpi_cliente_pct         AS double precision) AS kpi_cliente_pct,
			CAST(kpi_monto_pendiente     AS double precision) AS monto_pendiente,
			CAST(kpi_reembolso_pendiente AS double precision) AS reembolso_pendiente,

			CAST(kpi_reembolso_pendiente_owner AS double precision) AS reembolso_pendiente_owner,

			cnt_pendientes               AS pendientes,
			cnt_en_plazo                 AS en_plazo,
			cnt_vencidos                 AS vencidos,
			cnt_rechazados               AS rechazados,
			cnt_reembolso_pendiente      AS cnt_reembolso_pendiente,
			max_vencida_request_number   AS max_vencida_request_number,
			max_vencida_task_name        AS max_vencida_task_name,
			max_vencida_deadline::text   AS max_vencida_deadline,
			max_vencida_dias             AS max_vencida_dias
			FROM public.fn_rendicion_kpi_resumen(
			?::int,
			COALESCE(?::date, current_date),
			(
				CASE
				WHEN COALESCE(?, '') = '' THEN NULL::text[]
				ELSE string_to_array(replace(?, ', ', ','), ',')::text[]
				END
			),
			?::date,
  			?::date
			);
			`

	var rw row
	var res *gorm.DB

	var hoyStr, desdeStr, hastaStr interface{}

	if hoy != nil {
		hoyStr = hoy.Format("2006-01-02")
	} else {
		hoyStr = nil
	}

	if desde != nil {
		desdeStr = desde.Format("2006-01-02")
	} else {
		desdeStr = nil
	}

	if hasta != nil {
		hastaStr = hasta.Format("2006-01-02")
	} else {
		hastaStr = nil
	}

	res = r.db.WithContext(ctx).Raw(
		q,
		usuarioID,
		hoyStr,
		taskNamesCSV,
		taskNamesCSV,
		desdeStr,
		hastaStr,
	).Scan(&rw)

	if res.Error != nil {
		return kpi.RendicionItem{}, res.Error
	}

	var deadlinePtr *string
	if rw.MaxVencidaDeadline != "" {
		deadlinePtr = &rw.MaxVencidaDeadline
	}

	return kpi.RendicionItem{
		KPIPct:             rw.KPIPct,
		KPIClientePct:      rw.KPIClientePct,
		MontoPendiente:     rw.MontoPendiente,
		ReembolsoPendiente: rw.ReembolsoPendiente,

		KPIReembolsoPendienteOwner: rw.ReembolsoPendienteOwner,

		Pendientes:              rw.Pendientes,
		EnPlazo:                 rw.EnPlazo,
		Vencidos:                rw.Vencidos,
		Rechazados:              rw.Rechazados,
		CntReembolsoPendiente:   rw.CntReembolsoPendiente,
		MaxVencidaRequestNumber: rw.MaxVencidaRequestNumber,
		MaxVencidaTaskName:      rw.MaxVencidaTaskName,
		MaxVencidaDeadline:      deadlinePtr,
		MaxVencidaDias:          rw.MaxVencidaDias,
	}, nil
}
