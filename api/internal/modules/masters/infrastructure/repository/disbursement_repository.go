package persistence

import (
	"GoTest/internal/ctxkeys"
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/utils/filter"
	"context"
	"database/sql"
	"fmt"
	"log"
	"strconv"
	"strings"

	"gorm.io/gorm"
)

type DisbursementRepository struct {
	db   *gorm.DB
	base *BaseRepository[models.Disbursement]
}

func NewDisbursementRepository(db *gorm.DB) *DisbursementRepository {
	return &DisbursementRepository{
		base: NewBaseRepository[models.Disbursement](db),
		db:   db,
	}
}

func (r *DisbursementRepository) Create(d *models.Disbursement) error {
	return r.db.Debug().Create(d).Error
}

func (r *DisbursementRepository) GetByID(id uint) (*models.Disbursement, error) {
	var disbursement models.Disbursement
	err := r.db.Preload("SubflowState").Preload("ExpenseRequest").Preload("UsuarioAsignado").First(&disbursement, id).Error
	return &disbursement, err
}

func (r *DisbursementRepository) UpdateByID(d *models.Disbursement) error {
	var existingDisbursement models.Disbursement
	if err := r.db.First(&existingDisbursement, d.ID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("disbursement con ID %d no encontrado", d.ID)
		}
		return err
	}
	return r.db.Model(&models.Disbursement{}).Where("id = ?", d.ID).Updates(d).Error
}

func (r *DisbursementRepository) DeleteByID(id uint) error {
	return r.db.Delete(&models.Disbursement{}, id).Error
}

func (r *DisbursementRepository) List(status string) ([]*models.Disbursement, error) {
	var list []*models.Disbursement
	var err error
	if status == "" {
		err = r.db.Preload("SubflowState").Preload("ExpenseRequest").Preload("UsuarioAsignado").Find(&list).Error
	} else {
		err = r.db.Preload("SubflowState").Preload("ExpenseRequest").Preload("UsuarioAsignado").Where("status = ?", status).Find(&list).Error
	}
	return list, err
}

func (r *DisbursementRepository) ListAll(
	ctx context.Context,
	filters []filter.FieldSearch,
	pagination filter.Pagination,
) ([]*models.Disbursement, int64, error) {

	// Query base con el modelo (para que GORM seleccione todas las columnas correctas)
	q := r.db.WithContext(ctx).
		Model(&models.Disbursement{}).
		// SELECT DISTINCT disbursements.* (implícito) sin romper el preload
		Distinct()

	// ¿Necesitamos JOINs? si hay q global o filtros req.*
	needJoin := false
	if raw, _ := ctx.Value(ctxkeys.DisbursementQ).(string); strings.TrimSpace(raw) != "" {
		needJoin = true
	} else {
		for _, f := range filters {
			if strings.HasPrefix(f.Field, "req.") {
				needJoin = true
				break
			}
		}
	}
	if needJoin {
		q = q.Joins(`LEFT JOIN expense_requests AS req ON req.id = disbursements.expense_request_id`).
			Joins(`LEFT JOIN usuario AS owner ON owner.id = req.usuario_owner_id`).
			Joins(`LEFT JOIN employees AS emp ON emp.id = req.employee_id`).
			Joins(`LEFT JOIN business_units_bank_accounts AS bu_ba ON bu_ba.id = req.bank_account_id`)
	}

	// 🔎 Búsqueda global (TODO: OR único)
	if raw, _ := ctx.Value(ctxkeys.DisbursementQ).(string); strings.TrimSpace(raw) != "" {
		text := strings.TrimSpace(raw)
		p := "%" + text + "%"

		// patrón “sin espacios” para comparar cuentas destino con espacios/dígitos mezclados
		sinEspacios := strings.ReplaceAll(text, " ", "")
		ps := "%" + sinEspacios + "%"

		var orParts []string
		args := []interface{}{
			sql.Named("p", p),
			sql.Named("ps", ps),
		}

		// Campos de disbursements
		orParts = append(orParts,
			`COALESCE(disbursements.payment_doc_number,'') ILIKE @p`,
			`COALESCE(disbursements.accounting_entry_number,'') ILIKE @p`,
			`COALESCE(disbursements.user_created,'') ILIKE @p`,
			`COALESCE(disbursements.user_updated,'') ILIKE @p`,
			`CAST(disbursements.id AS TEXT) ILIKE @p`,
			`CAST(disbursements.expense_request_id AS TEXT) ILIKE @p`,
			`COALESCE(TO_CHAR(disbursements.bank_payment_date,'YYYY-MM-DD"T"HH24:MI:SS'),'') ILIKE @p`,
			`COALESCE(TO_CHAR(disbursements.date_created,'YYYY-MM-DD"T"HH24:MI:SS'),'') ILIKE @p`,
			`COALESCE(TO_CHAR(disbursements.date_updated,'YYYY-MM-DD"T"HH24:MI:SS'),'') ILIKE @p`,
		)

		// Campos de la solicitud (req.*) y relacionados (si JOIN activo)
		orParts = append(orParts,
			`COALESCE(req.request_number,'') ILIKE @p`,
			`COALESCE(req.title,'') ILIKE @p`,
			`COALESCE(req.description,'') ILIKE @p`,
			`CAST(req.amount AS TEXT) ILIKE @p`,

			// Fechas de solicitud en varios formatos
			`COALESCE(TO_CHAR(req.register_date,'YYYY-MM-DD'), '') ILIKE @p`,
			`COALESCE(TO_CHAR(req.register_date,'DD/MM/YYYY'), '') ILIKE @p`,
			`COALESCE(TO_CHAR(req.register_date,'YYYY/MM/DD'), '') ILIKE @p`,

			// Solicitante (username)
			`COALESCE(owner.username,'') ILIKE @p`,

			// Cuentas (origen/destino)
			`COALESCE(bu_ba.account_number,'') ILIKE @p`,
			// normalizamos espacios en la cuenta destino
			`COALESCE(regexp_replace(emp.associated_account,'\\s','','g'),'') ILIKE @ps`,
		)

		// Si el texto es numérico, agregamos match "fuerte" por IDs (PERO dentro del mismo OR)
		if n, err := strconv.Atoi(text); err == nil {
			orParts = append(orParts,
				`disbursements.id = @n`,
				`disbursements.expense_request_id = @n`,
				`req.id = @n`,
			)
			args = append(args, sql.Named("n", n))
		}

		q = q.Where("("+strings.Join(orParts, " OR ")+")", args...)
	}

	// Preloads necesarios (anidados incluidos)
	q = q.
		Preload("SubflowState").
		Preload("UsuarioAsignado").
		Preload("ExpenseRequest").
		Preload("ExpenseRequest.UsuarioOwner").
		Preload("ExpenseRequest.Employee").
		Preload("ExpenseRequest.BusinessUnitBankAccount")

	// ✨ El conteo y paginado lo hace BaseRepository con el mismo 'q'
	return r.base.ListAllWithQuery(ctx, q, filters, pagination)
}

func (r *DisbursementRepository) GetDisbursement(ctx context.Context, filters []filter.FieldSearch) (*models.Disbursement, error) {
	query := r.db.WithContext(ctx).Model(&models.Disbursement{})
	query.Preload("SubflowState")
	query.Preload("ExpenseRequest")
	query.Preload("UsuarioAsignado")
	lista, total, err := r.base.ListAllWithQuery(ctx, query, filters, filter.Pagination{Page: 1, PageSize: 1, SortBy: "date_created", SortDesc: true})
	if err != nil {
		return nil, fmt.Errorf("GetDisbursement listar: %w", err)
	}
	if len(lista) == 0 {
		return nil, fmt.Errorf("GetDisbursement no encontrado: %v", filters)
	}

	log.Printf("GetDisbursement total coincidentes: %d", total)
	return lista[0], nil
}
