package repository

import (
	app "GoTest/internal/modules/reports/application/usecase"
	"context"
	"fmt"
	"strings"
	"time"

	"GoTest/internal/utils"

	"gorm.io/gorm"
)

type EvolutionRepositoryPG struct {
	DB *gorm.DB
}

func NewEvolutionRepositoryPG(db *gorm.DB) *EvolutionRepositoryPG {
	return &EvolutionRepositoryPG{DB: db}
}

func (r *EvolutionRepositoryPG) Aggregate(
	ctx context.Context,
	tzName, trunc string,
	start, end time.Time,
	f app.EvolutionFilters,
) ([]app.EvolutionPoint, error) {

	// sanity
	switch trunc {
	case "day", "week", "month":
	default:
		trunc = "month"
	}

	fmt.Printf("[Aggregate] tz=%s trunc=%s start=%s end=%s (end es exclusivo en WHERE)\n",
		tzName, trunc,
		start.Format(time.RFC3339Nano),
		end.Format(time.RFC3339Nano),
	)

	q := r.DB.WithContext(ctx).
		Table("expense_requests as er").
		Select("date_trunc(?, register_date AT TIME ZONE ?) as bucket_start, SUM(amount) as total", trunc, tzName).
		Where("register_date IS NOT NULL").
		Where("register_date AT TIME ZONE ? >= ? AND register_date AT TIME ZONE ? <= ?", tzName, start, tzName, end).
		Where("er.is_reembolso = false")

	if f.UsuarioID != nil {
		q = q.Where("usuario_owner_id = ?", *f.UsuarioID)
	}
	if f.BusinessUnitID != nil {
		q = q.Where("business_unit_id = ?", *f.BusinessUnitID)
	}
	if f.ClientID != nil {
		q = q.Where("client_id = ?", *f.ClientID)
	}
	if f.ProjectID != nil {
		q = q.Where("project_id = ?", *f.ProjectID)
	}
	if f.GroupID != nil {
		q = q.Where("group_id = ?", *f.GroupID)
	}
	if f.ExcludeReembolso {
		q = q.Where("COALESCE(is_reembolso, false) = false")
	}

	// === 1) Filtro por eventos via EXISTS (usa alias 'er') ===
	aplicaFiltroEventos := false
	if ev, ok := utils.EventsFilterFrom(ctx); ok && (ev.ActionEvent != "" || len(ev.TaskNames) > 0) {
		aplicaFiltroEventos = true

		sub := r.DB.
			Select("1").
			Table("expense_request_events AS eve").
			Where("LOWER(eve.request_number) = LOWER(er.request_number)").
			Where("LOWER(eve.action_event) =  LOWER('completed')")

			//if ev.ActionEvent != "" {
			//	sub = sub.Where("LOWER(eve.action_event) = ?", strings.ToLower(ev.ActionEvent))
			//}

		if len(ev.TaskNames) > 0 {
			taskNames := make([]string, 0, len(ev.TaskNames))
			for _, t := range ev.TaskNames {
				taskNames = append(taskNames, strings.ToLower(strings.TrimSpace(t)))
			}
			sub = sub.Where("LOWER(eve.task_name) IN ?", taskNames)
		}

		q = q.Where("EXISTS (?)", sub)
	}

	var rows []app.EvolutionPoint
	err := q.
		Debug().
		Group("bucket_start").
		Order("bucket_start asc").
		Scan(&rows).Error

	fmt.Printf("[Aggregate] filtroEventos_aplicado=%v, filas=%d, err=%v\n", aplicaFiltroEventos, len(rows), err)
	for i, r := range rows {
		fmt.Printf("[Aggregate] #%02d bucket_start=%s unix=%d total=%.2f\n",
			i+1,
			r.BucketStart.Format(time.RFC3339Nano),
			r.BucketStart.Unix(),
			r.Total,
		)
	}

	return rows, err
}
