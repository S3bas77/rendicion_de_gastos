package repository

import (
	"context"
	"strings"

	kpi "GoTest/internal/modules/gastos/domain/models"

	"gorm.io/gorm"
)

type KPIRepository struct {
	db *gorm.DB
}

func NewKPIRepository(db *gorm.DB) *KPIRepository {
	return &KPIRepository{db: db}
}

func (r *KPIRepository) FetchResumenTipoKPIGlobal(ctx context.Context, usuarioID *int, flowStates []string) ([]kpi.Item, error) {
	// defaults
	if len(flowStates) == 0 {
		flowStates = []string{
			"Revision y aprobacion Direccion",
			"Revision y Aprobacion - Ant Corp",
		}
	}
	// Pasamos CSV y lo convertimos a text[] en SQL
	fsCSV := strings.Join(flowStates, ",")

	const q = `
SELECT
  usuario_asignado_id,
  expense_type,
  pendientes,
  en_plazo,
  vencidos,
  rechazadas,
  cumplimiento_aprobacion_pct
FROM fn_expense_resumen_tipo_kpi_global(
  ?::int,
  string_to_array(?, ',')::text[]
)
ORDER BY usuario_asignado_id, expense_type;
`

	var out []kpi.Item
	res := r.db.WithContext(ctx).Raw(q, usuarioID, fsCSV).Scan(&out)
	if res.Error != nil {
		return nil, res.Error
	}
	if out == nil {
		out = []kpi.Item{}
	}
	return out, nil
}
