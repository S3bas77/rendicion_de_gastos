package repository

import (
	"GoTest/internal/ctxkeys"
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/modules/adm/domain/ports"
	persistence "GoTest/internal/modules/masters/infrastructure/repository"
	"GoTest/internal/utils"
	"GoTest/internal/utils/filter"
	"context"
	"fmt"
	"log"
	"math"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

type RequestRepository struct {
	base persistence.BaseRepository[models.ExpenseRequest]
	db   *gorm.DB
}

func NewRequestRepository(db *gorm.DB) ports.RequestPort {
	return &RequestRepository{
		base: *persistence.NewBaseRepository[models.ExpenseRequest](db),
		db:   db,
	}
}

func (s *RequestRepository) AutoMigrate() error {
	return s.db.AutoMigrate(&models.ExpenseRequest{})
}

func (s *RequestRepository) Create(solicitud *models.ExpenseRequest) error {
	return s.db.Create(solicitud).Error
}

func (s *RequestRepository) UpdateByID(solicitud *models.ExpenseRequest) error {
	businessUnit, err := s.GetByID(uint(solicitud.ID))
	if err != nil {
		return err
	}
	return s.db.Debug().Model(businessUnit).Omit("date_created").Updates(solicitud).Error
}

func (s *RequestRepository) Delete(id uint) error {
	panic("unimplemented")
}

func (s *RequestRepository) Exists(id uint) (bool, error) {
	panic("unimplemented")
}

func (s *RequestRepository) FindByCondition(condition map[string]interface{}) ([]models.ExpenseRequest, error) {
	var solicitud []models.ExpenseRequest
	err := s.db.Where(condition).Find(&solicitud).Error
	return solicitud, err
}

func (s *RequestRepository) GetAll(page int, pageSize int, tipoSolicitud string) ([]models.ExpenseRequest, int64, error) {
	var solicitud []models.ExpenseRequest
	var total int64
	offset := (page - 1) * pageSize

	if err := s.db.Model(&models.ExpenseRequest{}).
		Where("expense_type = ?", tipoSolicitud).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := s.db.
		Preload("Group").
		Preload("RequestStatus").
		Preload("Disbursement").
		Preload("BusinessUnit").
		Preload("UsuarioOwner").
		Preload("UsuarioAsignado").
		Preload("Employee").
		Preload("CurrencyType").
		Preload("Client").
		Preload("RequestingClient").
		Preload("Project").
		Preload("PracticalArea").
		Preload("PaymentType").
		Preload("RequestType").
		Preload("Priority").
		Preload("BusinessUnitBankAccount").
		Where("expense_type = ?", tipoSolicitud).
		Limit(pageSize).
		Offset(offset).
		Order("id DESC").
		Find(&solicitud).Error; err != nil {
		return nil, 0, err
	}
	return solicitud, total, nil
}

func (s *RequestRepository) GetByID(id uint) (*models.ExpenseRequest, error) {
	var obj models.ExpenseRequest
	if err := s.db.
		Preload("Group").
		Preload("RequestStatus").
		Preload("Disbursement").
		Preload("BusinessUnit").
		Preload("UsuarioOwner").
		Preload("UsuarioAsignado").
		Preload("Employee").
		Preload("CurrencyType").
		Preload("Client").
		Preload("RequestingClient").
		Preload("Project").
		Preload("PracticalArea").
		Preload("PaymentType").
		Preload("RequestType").
		Preload("Priority").
		Preload("BusinessUnitBankAccount").
		Preload("RendicionCabecera").
		Preload("RendicionCabecera.Detalles").
		Preload("ExpenseRequestEvents").
		Preload("ExpenseRequestEvents.UsuarioAsignado").
		Preload("ExpenseRequestEvents.Group").
		First(&obj, id).Error; err != nil {
		return nil, err
	}

	// Resolver Beneficiary igual que en ListAll
	if err := s.attachBeneficiaryForOne(context.Background(), &obj); err != nil {
		log.Printf("error resolviendo beneficiario en GetByID(%d): %v", id, err)
	}

	if err := s.attachTotalsForPage(context.Background(), []*models.ExpenseRequest{&obj}); err != nil {
		log.Printf("error adjuntando totales en GetByID(%d): %v", id, err)
	}

	return &obj, nil
}

func (s *RequestRepository) attachBeneficiaryForOne(ctx context.Context, r *models.ExpenseRequest) error {
	if r == nil {
		return nil
	}

	type beneficiaryProbe struct {
		ID int `gorm:"column:id"`

		EmpCode         *string `gorm:"column:emp_code"`
		EmpName         *string `gorm:"column:emp_name"`
		EmpBankName     *string `gorm:"column:emp_bank_name"`
		EmpBankAccount  *string `gorm:"column:emp_bank_account"`
		EmpAssocAccount *string `gorm:"column:emp_assoc_account"`

		SupCode         *string `gorm:"column:sup_code"`
		SupName         *string `gorm:"column:sup_name"`
		SupBankName     *string `gorm:"column:sup_bank_name"`
		SupBankAccount  *string `gorm:"column:sup_bank_account"`
		SupAssocAccount *string `gorm:"column:sup_assoc_account"`
	}

	var p beneficiaryProbe
	if err := s.db.WithContext(ctx).
		Table("expense_requests AS er").
		Joins("LEFT JOIN employees e ON e.employee_sap_code = er.business_partners_id").
		Joins("LEFT JOIN suppliers s ON s.supplier_sap_code = er.business_partners_id").
		Where("er.id = ?", r.ID).
		Select(`
			er.id AS id,

			e.employee_sap_code   AS emp_code,
			e.full_name           AS emp_name,
			e.bank_name           AS emp_bank_name,
			e.bank_account        AS emp_bank_account,
			e.associated_account  AS emp_assoc_account,

			s.supplier_sap_code   AS sup_code,
			s.supplier_name       AS sup_name,
			s.bank_name           AS sup_bank_name,
			s.bank_account        AS sup_bank_account,
			s.associated_account  AS sup_assoc_account
		`).
		Scan(&p).Error; err != nil {
		return err
	}

	switch {
	case p.EmpCode != nil && *p.EmpCode != "":
		// Beneficiario EMPLEADO
		r.Beneficiary = &models.BeneficiaryDTO{
			Type:              "EMPLOYEE",
			Code:              *p.EmpCode,
			Name:              coalesceStr(p.EmpName),
			BankName:          coalesceStr(p.EmpBankName),
			BankAccount:       coalesceStr(p.EmpBankAccount),
			AssociatedAccount: coalesceStr(p.EmpAssocAccount),
		}

	case p.SupCode != nil && *p.SupCode != "":
		// Beneficiario PROVEEDOR (SUPPLIER)
		r.Beneficiary = &models.BeneficiaryDTO{
			Type:              "SUPPLIER", // cambia el literal si en el front usas otro (por ejemplo "PROVEEDOR")
			Code:              *p.SupCode,
			Name:              coalesceStr(p.SupName),
			BankName:          coalesceStr(p.SupBankName),
			BankAccount:       coalesceStr(p.SupBankAccount),
			AssociatedAccount: coalesceStr(p.SupAssocAccount),
		}

	default:
		r.Beneficiary = nil
	}

	return nil
}

func (s *RequestRepository) GetByRequestNumber(codigoSolicitud string) (*models.ExpenseRequest, error) {
	var obj models.ExpenseRequest

	result := s.db.Preload("Group").
		Preload("RequestStatus").
		Preload("Disbursement").
		Preload("BusinessUnit").
		Preload("UsuarioOwner").
		Preload("UsuarioAsignado").
		Preload("Employee").
		Preload("CurrencyType").
		Preload("Client").
		Preload("RequestingClient").
		Preload("Project").
		Preload("PracticalArea").
		Preload("PaymentType").
		Preload("RequestType").
		Preload("Priority").
		Preload("Group").
		Preload("BusinessUnitBankAccount").
		Where("request_number = ?", codigoSolicitud).First(&obj)
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, fmt.Errorf("solicitud no encontrada")
	}
	return &obj, nil
}

func (s *RequestRepository) UpdateRequest(asignado models.Usuario, requestCode string, processInstanceId, requestStatusId int, dataTask map[string]interface{}) (int, error) {
	solicitud, err := s.GetByRequestNumber(requestCode)
	if err != nil {
		return 0, err
	}

	updates := map[string]interface{}{
		"request_status_id":   requestStatusId,
		"jbpm_process_id":     processInstanceId,
		"jbpm_task_id":        dataTask["taskId"],
		"group_id":            dataTask["group"],
		"asigned_to":          asignado.NombreCompleto,
		"usuario_asignado_id": asignado.ID,
	}

	log.Printf("Actualizar solicitud %d con updates: %+v\n", solicitud.ID, updates)

	if err := s.db.Model(solicitud).Omit("RequestStatus").Updates(updates).Error; err != nil {
		log.Printf("Error al actualizar solicitud: %v", err)
		return 0, err
	}
	return solicitud.ID, nil
}

func (s *RequestRepository) UpdateRequestID(expenseRequest *models.ExpenseRequest, dataTask map[string]interface{}) (int, error) {
	if len(dataTask) == 0 {
		return 0, fmt.Errorf("no se proporcionaron cambios para actualizar")
	}
	log.Printf("Actualizar solicitud %d con updates: %+v\n", expenseRequest.ID, dataTask)

	if err := s.db.Model(expenseRequest).Updates(dataTask).Error; err != nil {
		log.Printf("Error al actualizar solicitud: %v", err)
		return 0, err
	}
	return expenseRequest.ID, nil
}

func (s *RequestRepository) GetByGroup(groupId int, tipoSolicitud string, page int, pageSize int) ([]models.ExpenseRequest, int64, error) {
	var solicitud []models.ExpenseRequest
	var total int64
	offset := (page - 1) * pageSize

	if err := s.db.Model(&models.ExpenseRequest{}).
		Where("expense_type = ?", tipoSolicitud).
		Where("group_id = ?", groupId).
		Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := s.db.
		Preload("Group").
		Preload("RequestStatus").
		Preload("Disbursement").
		Preload("BusinessUnit").
		Preload("UsuarioOwner").
		Preload("UsuarioAsignado").
		Preload("Employee").
		Preload("CurrencyType").
		Preload("Client").
		Preload("RequestingClient").
		Preload("Project").
		Preload("PracticalArea").
		Preload("PaymentType").
		Preload("RequestType").
		Preload("Priority").
		Preload("BusinessUnitBankAccount").
		Where("expense_type = ?", tipoSolicitud).
		Where("group_id = ?", groupId).
		Limit(pageSize).
		Offset(offset).
		Order("id DESC").
		Find(&solicitud).Error; err != nil {
		return nil, 0, err
	}
	return solicitud, total, nil
}

func (s *RequestRepository) GetByOwner(owner string, tipoSolicitud string, page int, pageSize int) ([]models.ExpenseRequest, int64, error) {
	var solicitud []models.ExpenseRequest
	var total int64
	offset := (page - 1) * pageSize

	if err := s.db.Model(&models.ExpenseRequest{}).
		Where("expense_type = ?", tipoSolicitud).
		Where("owner = ?", owner).
		Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := s.db.
		Preload("Group").
		Preload("RequestStatus").
		Preload("Disbursement").
		Preload("BusinessUnit").
		Preload("UsuarioOwner").
		Preload("UsuarioAsignado").
		Preload("Employee").
		Preload("CurrencyType").
		Preload("Client").
		Preload("RequestingClient").
		Preload("Project").
		Preload("PracticalArea").
		Preload("PaymentType").
		Preload("RequestType").
		Preload("Priority").
		Preload("BusinessUnitBankAccount").
		Where("expense_type = ?", tipoSolicitud).
		Where("owner = ?", owner).
		Limit(pageSize).
		Offset(offset).
		Order("id DESC").
		Find(&solicitud).Error; err != nil {
		return nil, 0, err
	}
	return solicitud, total, nil
}

func (s *RequestRepository) GetAsignation(statusId int, userAsigned string, tipoSolicitud string, page int, pageSize int) ([]models.ExpenseRequest, int64, error) {
	var solicitud []models.ExpenseRequest
	var total int64
	offset := (page - 1) * pageSize

	if err := s.db.Model(&models.ExpenseRequest{}).
		Where("request_status_id = ?", statusId).
		Where("expense_type = ?", tipoSolicitud).
		Where("asigned_to = ?", userAsigned).
		Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := s.db.
		Preload("Group").
		Preload("RequestStatus").
		Preload("Disbursement").
		Preload("BusinessUnit").
		Preload("UsuarioOwner").
		Preload("UsuarioAsignado").
		Preload("Employee").
		Preload("CurrencyType").
		Preload("Client").
		Preload("RequestingClient").
		Preload("Project").
		Preload("PracticalArea").
		Preload("PaymentType").
		Preload("RequestType").
		Preload("Priority").
		Preload("BusinessUnitBankAccount").
		Where("request_status_id = ?", statusId).
		Where("expense_type = ?", tipoSolicitud).
		Where("asigned_to = ?", userAsigned).
		Limit(pageSize).
		Offset(offset).
		Order("id DESC").
		Find(&solicitud).Error; err != nil {
		return nil, 0, err
	}
	return solicitud, total, nil
}

// ===== Tablas/columnas relevantes =====
const (
	// Eventos
	tblEvents         = "expense_request_events"
	colEvtRN          = "request_number"
	colEvtFlowState   = "task_name"
	colEvtActionEvent = "action_event"
	colEvtEndDate     = "end_date"

	// Rendición (cabecera/detalle)
	tblRendCab        = "rendicion_cabecera"
	colRendCabID      = "id"
	colRendCabRN      = "request_number"
	tblRendDet        = "rendicion_detalle"
	colRendDetCabID   = "rendicion_cabecera_id"
	colRendDetImporte = "respaldo_importe"

	// Requests
	tblReq   = "expense_requests"
	colReqID = "id"
	colReqRN = "request_number"
)

// Calcula y adjunta totales por cada fila de la página actual.
// No calcula “devolución pagada”.
func (s *RequestRepository) attachTotalsForPage(ctx context.Context, rows []*models.ExpenseRequest) error {
	if len(rows) == 0 {
		return nil
	}

	ids := make([]int, 0, len(rows))
	rnList := make([]string, 0, len(rows))
	amountByRN := make(map[string]float64, len(rows))
	isReembolsoByRN := make(map[string]*bool, len(rows))

	for _, r := range rows {
		ids = append(ids, r.ID)
		rn := strings.ToLower(strings.TrimSpace(r.RequestNumber))
		if rn != "" {
			rnList = append(rnList, rn)
			amountByRN[rn] = r.Amount
			// usar puntero existente del modelo para respetar nulos si aplica
			isReembolsoByRN[rn] = &r.IsReembolso
		}
	}

	// 1) Suma rendida por request_number
	type sumaRendido struct {
		RN      string  `gorm:"column:rn"`
		Rendido float64 `gorm:"column:total_rendido"`
	}
	var rendidos []sumaRendido

	err := s.db.WithContext(ctx).Raw(`
		WITH page_rn AS (
			SELECT LOWER(`+colReqRN+`) AS rn
			FROM `+tblReq+`
			WHERE `+colReqID+` IN (?)
		)
		SELECT LOWER(c.`+colRendCabRN+`) AS rn,
			   COALESCE(SUM(d.`+colRendDetImporte+`), 0) AS total_rendido
		FROM page_rn pr
		LEFT JOIN `+tblRendCab+` c ON LOWER(c.`+colRendCabRN+`) = pr.rn
		LEFT JOIN `+tblRendDet+` d ON d.`+colRendDetCabID+` = c.`+colRendCabID+`
		GROUP BY LOWER(c.`+colRendCabRN+`)
	`, ids).Scan(&rendidos).Error
	if err != nil {
		return err
	}
	rendidoByRN := map[string]float64{}
	for _, x := range rendidos {
		rendidoByRN[strings.ToLower(x.RN)] = x.Rendido
	}

	// 2) Reembolso pagado según eventos (solo se considera si is_reembolso == false)
	type pagoReembolso struct {
		RN     string `gorm:"column:rn"`
		Pagado bool   `gorm:"column:pagado"`
	}
	var pagosReembolso []pagoReembolso

	err = s.db.WithContext(ctx).Raw(`
		SELECT LOWER(e.`+colEvtRN+`) AS rn, TRUE AS pagado
		FROM `+tblEvents+` e
		WHERE LOWER(e.`+colEvtRN+`) IN (?)
		  AND e.`+colEvtFlowState+` = 'Registro RG en Sistema contable SAP'
		  AND (e.`+colEvtActionEvent+` = 'completed' OR e.`+colEvtEndDate+` IS NOT NULL)
		GROUP BY LOWER(e.`+colEvtRN+`)
	`, rnList).Scan(&pagosReembolso).Error
	if err != nil {
		return err
	}
	reembolsoPagadoRN := map[string]bool{}
	for _, x := range pagosReembolso {
		reembolsoPagadoRN[strings.ToLower(x.RN)] = x.Pagado
	}

	// 3) Armar totales por fila con la regla indicada
	for i := range rows {
		r := rows[i]
		rn := strings.ToLower(strings.TrimSpace(r.RequestNumber))
		if rn == "" {
			continue
		}
		amount := amountByRN[rn]
		rendido := rendidoByRN[rn]
		diff := rendido - amount

		// saldo a rendir cuando sobró dinero
		saldoARendir := 0.0
		if diff < 0 {
			saldoARendir = -diff
		}

		// Solo contar reembolso pagado si is_reembolso == false
		isReembolso := false
		if v := isReembolsoByRN[rn]; v != nil {
			isReembolso = *v
		}
		pagadoReembolso := false
		if !isReembolso {
			pagadoReembolso = reembolsoPagadoRN[rn]
		}

		devuelto := 0.0
		aReembolsar := 0.0

		if diff > 0 {
			// faltó dinero => reembolso
			if pagadoReembolso {
				// cubierto, se refleja en “devuelto”
				devuelto = diff
				aReembolsar = 0
			} else {
				// pendiente de reembolso
				aReembolsar = diff
			}
		} else {
			// diff <= 0: no hay devolución contable pagada a calcular aquí
			devuelto = 0
			aReembolsar = 0
		}

		r.Totals = &models.RequestTotals{
			RequestNumber:   r.RequestNumber,
			Rendido:         round2(rendido),
			Diff:            round2(diff),
			SaldoARendir:    round2(saldoARendir),
			Devuelto:        round2(devuelto),
			AReembolsar:     round2(aReembolsar),
			ReembolsoPagado: pagadoReembolso,
		}
	}
	return nil
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func parseActionEvent(raw string) (mode, val string) {
	s := strings.ToLower(strings.TrimSpace(raw))
	switch s {
	case "", "__none__", "none":
		return "none", ""
	case "__empty__", "empty":
		return "empty", ""
	}

	// Operadores explícitos
	if strings.HasPrefix(s, "ne:") {
		return "ne", strings.TrimSpace(strings.TrimPrefix(s, "ne:"))
	}
	if strings.HasPrefix(s, "eq:") {
		return "eq", strings.TrimSpace(strings.TrimPrefix(s, "eq:"))
	}
	if strings.HasPrefix(s, "!=") {
		return "ne", strings.TrimSpace(strings.TrimPrefix(s, "!="))
	}
	if strings.HasPrefix(s, "=") {
		return "eq", strings.TrimSpace(strings.TrimPrefix(s, "="))
	}

	// Por defecto: igualdad
	return "eq", s
}

func (s *RequestRepository) ListAll(
	ctx context.Context,
	filters []filter.FieldSearch, groupName string,
	pagination filter.Pagination,
) ([]*models.ExpenseRequest, int64, error) {

	// 0) Alias base
	query := s.db.WithContext(ctx).
		Table("expense_requests AS er").
		Model(&models.ExpenseRequest{})

	// Determinar si es admin
	isAdmin := strings.EqualFold(strings.TrimSpace(groupName), "GRUPO_ADMIN")
	//log.Printf("[RequestRepository.ListAll] groupName=%q isAdmin=%v", groupName, isAdmin)

	// --- capturar y extraer usuario_asignado_id para decidir dónde aplicar
	var usuarioAsignadoFromQuery *int
	clean0 := make([]filter.FieldSearch, 0, len(filters))
	for _, f := range filters {
		if strings.EqualFold(f.Field, "usuario_asignado_id") {
			switch v := f.Value.(type) {
			case int:
				usuarioAsignadoFromQuery = &v
			case int32:
				x := int(v)
				usuarioAsignadoFromQuery = &x
			case int64:
				x := int(v)
				usuarioAsignadoFromQuery = &x
			case float64:
				x := int(v)
				usuarioAsignadoFromQuery = &x
			case string:
				if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
					usuarioAsignadoFromQuery = &n
				}
			}
			continue
		}
		clean0 = append(clean0, f)
	}

	// fallback desde ctx (permite pasar ?usuario_asignado_id=7 plano)
	if usuarioAsignadoFromQuery == nil {
		if n, ok := utils.QueryInt(ctx, "usuario_asignado_id"); ok {
			usuarioAsignadoFromQuery = &n
		}
	}

	// ----------------------------------------------------------------
	// 1) Filtro por eventos via EXISTS(eve...)
	//    Guardamos el subquery para decidir más adelante
	//    si el subflujo se aplica globalmente o solo a completed.
	// ----------------------------------------------------------------
	var (
		hadEventsFilter    bool
		eventsSub          *gorm.DB //👈👈👈 Añade esto
		eventsHasCompleted bool     //👈👈👈 Añade esto
		eventsHasObserved  bool     //👈👈👈 Añade esto
	)

	if ev, ok := utils.EventsFilterFrom(ctx); ok && (ev.ActionEvent != "" || len(ev.ActionEvents) > 0 || len(ev.TaskNames) > 0) {
		hadEventsFilter = true

/* 		log.Printf("[RequestRepository.ListAll] EventsFilterFrom: ActionEvent=%q ActionEvents=%v TaskNames=%v UsuarioAsignadoID=%v groupName=%q",
			ev.ActionEvent, ev.ActionEvents, ev.TaskNames, ev.UsuarioAsignadoID, groupName,
		) */

		sub := s.db.
			Select("1").
			Table("expense_request_events AS eve").
			Where("eve.request_number = er.request_number")

		// --- 1.1) action_event: uno o varios
		allEvents := make([]string, 0, len(ev.ActionEvents)+1)
		for _, v := range ev.ActionEvents {
			if s := strings.ToLower(strings.TrimSpace(v)); s != "" {
				allEvents = append(allEvents, s)
			}
		}
		if ev.ActionEvent != "" && len(allEvents) == 0 {
			allEvents = append(allEvents, strings.ToLower(strings.TrimSpace(ev.ActionEvent)))
		}

		//👈👈👈 Añade esto: banderas para el caso "completed + observed"
		for _, raw := range allEvents {
			switch strings.ToLower(strings.TrimSpace(raw)) {
			case "completed":
				eventsHasCompleted = true
			case "observed":
				eventsHasObserved = true
			}
		}

		if len(allEvents) == 1 {
			mode, val := parseActionEvent(allEvents[0])
			switch mode {
			case "empty":
				sub = sub.Where("(eve.action_event IS NULL OR btrim(eve.action_event) = '')")
			case "ne":
				sub = sub.Where("lower(coalesce(eve.action_event, '')) <> ?", strings.ToLower(strings.TrimSpace(val)))
			case "eq":
				sub = sub.Where("lower(coalesce(eve.action_event, '')) = ?", strings.ToLower(strings.TrimSpace(val)))
			case "none":
			}
		} else if len(allEvents) > 1 {
			var (
				wantEmpty bool
				inVals    []string
			)

			for _, raw := range allEvents {
				s := strings.ToLower(strings.TrimSpace(raw))
				switch s {
				case "_empty_", "empty":
					wantEmpty = true
				case "_none_", "none", "":
				default:
					inVals = append(inVals, s)
				}
			}

			if wantEmpty && len(inVals) == 0 {
				sub = sub.Where("(eve.action_event IS NULL OR btrim(eve.action_event) = '')")
			} else if wantEmpty && len(inVals) > 0 {
				sub = sub.Where(
					"((eve.action_event IS NULL OR btrim(eve.action_event) = '') OR lower(coalesce(eve.action_event, '')) IN ?)",
					inVals,
				)
			} else if len(inVals) > 0 {
				sub = sub.Where("lower(coalesce(eve.action_event, '')) IN ?", inVals)
			}
		}

		// --- 1.2) task_name IN (...)
		if len(ev.TaskNames) > 0 {
			taskNames := make([]string, 0, len(ev.TaskNames))
			for _, t := range ev.TaskNames {
				if s := strings.TrimSpace(t); s != "" {
					taskNames = append(taskNames, strings.ToLower(s))
				}
			}
			if len(taskNames) > 0 {
				sub = sub.Where("lower(eve.task_name) IN ?", taskNames)
			}
		}

		// --- 1.3) usuario_asignado_id aplicado sobre eventos (no admin)
		if !isAdmin {
			if ev.UsuarioAsignadoID != nil {
				//log.Printf("[RequestRepository.ListAll] aplicando filtro eve.usuario_asignado_id = %d (desde EventsFilter)", *ev.UsuarioAsignadoID)
				sub = sub.Where("eve.usuario_asignado_id = ?", *ev.UsuarioAsignadoID)
			} else if usuarioAsignadoFromQuery != nil {
				//log.Printf("[RequestRepository.ListAll] aplicando filtro eve.usuario_asignado_id = %d (desde query)", *usuarioAsignadoFromQuery)
				sub = sub.Where("eve.usuario_asignado_id = ?", *usuarioAsignadoFromQuery)
			} else {
				//log.Printf("[RequestRepository.ListAll] NO tengo usuario_asignado_id ni en EventsFilter ni en query, no filtro por usuario en eventos")
			}
		} else {
			//log.Printf("[RequestRepository.ListAll] isAdmin=true, NO filtro por usuario_asignado_id en eventos")
		}

		eventsSub = sub //👈👈👈 Añade esto (NO aplicamos EXISTS aún)
	}

	// Si NO hubo filtro de eventos y vino usuario_asignado_id, aplica contra ER (no admin)
	if !hadEventsFilter && usuarioAsignadoFromQuery != nil && !isAdmin {
		//log.Printf("[RequestRepository.ListAll] filtro ER por usuario_asignado_id = %d (no admin)", *usuarioAsignadoFromQuery)
		query = query.Where("er.usuario_asignado_id = ?", *usuarioAsignadoFromQuery)
	} else if isAdmin && usuarioAsignadoFromQuery != nil {
		//log.Printf("[RequestRepository.ListAll] isAdmin=true, ignoro filtro usuario_asignado_id a nivel ER (valor=%d)", *usuarioAsignadoFromQuery)
	}

	// 2) Preloads
	query = query.
		Preload("Group").
		Preload("RequestStatus").
		Preload("Disbursement").
		Preload("BusinessUnit").
		Preload("UsuarioOwner").
		Preload("UsuarioAsignado").
		Preload("UsuarioAsignado.Employee").
		Preload("Employee").
		Preload("CurrencyType").
		Preload("Client").
		Preload("RequestingClient").
		Preload("Project").
		Preload("PracticalArea").
		Preload("PaymentType").
		Preload("RequestType").
		Preload("Priority").
		Preload("BusinessUnitBankAccount").
		Preload("RendicionCabecera")

	// 3) Rango de fechas por TZ
	if dr, ok := utils.DateRangeFrom(ctx); ok && dr.HasRange && dr.Field != "" {
		fmap := map[string]string{
			"register_date":  "er.register_date",
			"registerdate":   "er.register_date",
			"due_date":       "er.due_date",
			"duedate":        "er.due_date",
			"rendition_date": "er.rendition_date",
			"renditiondate":  "er.rendition_date",
		}
		key := strings.ToLower(strings.ReplaceAll(dr.Field, " ", ""))
		col, ok := fmap[key]
		if !ok {
			col = "er.register_date"
		}

		tz := "UTC"
		if tzCtx, ok := ctxkeys.TZ(ctx); ok && tzCtx != "" {
			tz = tzCtx
		}
		loc, err := time.LoadLocation(tz)
		if err != nil {
			loc = time.UTC
		}
		startDate := dr.StartUTC.In(loc).Format("2006-01-02")
		endDate := dr.EndUTC.Add(-time.Nanosecond).In(loc).Format("2006-01-02")

		query = query.Where(
			fmt.Sprintf("(%s AT TIME ZONE ?)::date BETWEEN ?::date AND ?::date", col),
			tz, startDate, endDate,
		)
	}

	// 4) Extraer búsqueda global y limpiar el resto
	var global string
	clean := make([]filter.FieldSearch, 0, len(clean0))
	for _, f := range clean0 {
		if f.Field == "__global" && strings.EqualFold(f.Operator, "glike") {
			if s, ok := f.Value.(string); ok {
				global = s
			}
			continue
		}
		clean = append(clean, f)
	}

	// 5) Capturar múltiples jbpm_instance_state
	states := make([]string, 0, 5)
	rest := make([]filter.FieldSearch, 0, len(clean))
	for _, f := range clean {
		if strings.EqualFold(f.Field, "jbpm_instance_state") {
			switch v := f.Value.(type) {
			case []string:
				for _, s2 := range v {
					if s := strings.TrimSpace(s2); s != "" {
						states = append(states, s)
					}
				}
			case string:
				if s := strings.TrimSpace(v); s != "" {
					states = append(states, s)
				}
			}
			continue
		}
		rest = append(rest, f)
	}
	clean = rest
	if len(states) > 0 {
		query = query.Where("er.jbpm_instance_state IN ?", states)
	}

	// 5b) Filtro directo por flow_state
	if fs, ok := utils.QueryString(ctx, "flow_state"); ok {
		fs = strings.TrimSpace(fs)
		if fs != "" {
			query = query.Where("lower(btrim(er.flow_state)) = lower(?)", fs)
		}
	} else if fsIn, ok := utils.QueryString(ctx, "flow_state__in"); ok {
		fsIn = strings.TrimSpace(fsIn)
		if fsIn != "" {
			vals := make([]string, 0)
			for _, p := range strings.Split(fsIn, ",") {
				if s := strings.TrimSpace(p); s != "" {
					vals = append(vals, strings.ToLower(s))
				}
			}
			if len(vals) > 0 {
				query = query.Where("lower(btrim(er.flow_state)) IN ?", vals)
			}
		}
	}

	// 6) Filtro por subflujo de desembolso (eq / in) usando EXISTS(disbursements)
	var (
		subflowEq *int
		subflowIn []int
	)
	rest2 := make([]filter.FieldSearch, 0, len(clean))
	for _, f := range clean {
		switch {
		case strings.EqualFold(f.Field, "desembolso_subflow_state_id") && strings.EqualFold(f.Operator, "eq"):
			switch v := f.Value.(type) {
			case int:
				subflowEq = &v
			case int32:
				vv := int(v)
				subflowEq = &vv
			case int64:
				vv := int(v)
				subflowEq = &vv
			case float64:
				vv := int(v)
				subflowEq = &vv
			case string:
				if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
					subflowEq = &n
				}
			}
			continue
		case strings.EqualFold(f.Field, "desembolso_subflow_state_id") && strings.EqualFold(f.Operator, "in"):
			switch v := f.Value.(type) {
			case []int:
				subflowIn = append(subflowIn, v...)
			case []any:
				for _, it := range v {
					switch n := it.(type) {
					case int:
						subflowIn = append(subflowIn, n)
					case float64:
						subflowIn = append(subflowIn, int(n))
					case string:
						if x, err := strconv.Atoi(strings.TrimSpace(n)); err == nil {
							subflowIn = append(subflowIn, x)
						}
					}
				}
			case string:
				for _, p := range strings.Split(v, ",") {
					if x, err := strconv.Atoi(strings.TrimSpace(p)); err == nil {
						subflowIn = append(subflowIn, x)
					}
				}
			}
			continue
		}
		rest2 = append(rest2, f)
	}
	clean = rest2

	// Fallbacks desde query plano
	if subflowEq == nil {
		if vv, ok := utils.QueryInt(ctx, "desembolso_subflow_state_id__eq"); ok {
			subflowEq = &vv
		}
	}
	if len(subflowIn) == 0 {
		if sIn, ok := utils.QueryString(ctx, "desembolso_subflow_state_id__in"); ok && strings.TrimSpace(sIn) != "" {
			for _, p := range strings.Split(sIn, ",") {
				if x, err := strconv.Atoi(strings.TrimSpace(p)); err == nil {
					subflowIn = append(subflowIn, x)
				}
			}
		}
	}

	//👈👈👈 Añade esto: detectar el caso histórico mixto
	specialMixedHistorico := hadEventsFilter && eventsHasCompleted && eventsHasObserved && subflowEq != nil

	// 6.1) Aplicar subflujo SOLO si NO es el caso mixto
	if !specialMixedHistorico {
		if subflowEq != nil {
			query = query.Where(`
				EXISTS (
					SELECT 1
					FROM disbursements d
					WHERE d.expense_request_id = er.id
					  AND d.subflow_state_id = ?
				)`, *subflowEq)
		} else if len(subflowIn) > 0 {
			query = query.Where(`
				EXISTS (
					SELECT 1
					FROM disbursements d
					WHERE d.expense_request_id = er.id
					  AND d.subflow_state_id IN ?
				)`, subflowIn)
		}
	}

	// 6.2) Ahora sí aplicamos el EXISTS de eventos
	//      Si es mixto, el subflujo se exige SOLO a completed.
	if eventsSub != nil {
		if specialMixedHistorico {
			eventsSub = eventsSub.Where(`
				(
					lower(coalesce(eve.action_event, '')) = 'observed'
					OR
					(
						lower(coalesce(eve.action_event, '')) = 'completed'
						AND EXISTS (
							SELECT 1
							FROM disbursements d
							WHERE d.expense_request_id = er.id
							  AND d.subflow_state_id = ?
						)
					)
				)`, *subflowEq)
		}

		query = query.Where("EXISTS (?)", eventsSub)
	}

	// 7) Global search
	if strings.TrimSpace(global) != "" {
		tz, ok := ctxkeys.TZ(ctx)
		if !ok || tz == "" {
			tz = "UTC"
		}
		query = applyGlobalSearch(query, "er", tz, global)
	}
	if pagination.SortBy != "" {

		allowedSortFields := map[string]string{
			"id":                            "er.id",
			"status":                        "er.status",
			"amount":                        "er.amount",
			"sap_disbursements_date":        "d.sap_disbursements_date",
			"request_number":                "er.request_number",
			"register_date":                 "er.register_date",
			"title":                         "er.title",
			"beneficiary_name":              "e.full_name",
			"usuario_owner_nombre_completo": "u.nombre_completo",
		}

		col, ok := allowedSortFields[pagination.SortBy]
		if !ok {
			return nil, 0, fmt.Errorf("invalid sort field: %s", pagination.SortBy)
		}

		if pagination.SortBy == "sap_disbursements_date" {
			query = query.Joins(`LEFT JOIN disbursements d ON d.expense_request_id = er.id`)
		}
		if pagination.SortBy == "beneficiary_name" {
			query = query.Joins("LEFT JOIN employees e ON e.employee_sap_code = er.business_partners_id")
		}
		if pagination.SortBy == "usuario_owner_nombre_completo" {
			query = query.Joins(`LEFT JOIN usuario u ON u.id = er.usuario_owner_id`)
		}
		/* if pagination.SortDesc {
			col += " DESC"
		}

		query = query.Order(col) */
		pagination.SortBy = col
	}
	var columnMap = map[string]string{
		"status":       "er.status",
		"expense_type": "er.expense_type",
	}
	for i := range clean {
		if col, ok := columnMap[clean[i].Field]; ok {
			clean[i].Field = col
		}
	}
	// 8) Ejecutar consulta paginada
	rows, total, err := s.base.ListAllWithQuery(ctx, query, clean, pagination)
	if err != nil {
		return nil, 0, fmt.Errorf("error al obtener solicitudes: %w", err)
	}
	if len(rows) == 0 {
		return rows, total, nil
	}

	// 9) Resolver beneficiario para los IDs de la página
	ids := make([]int, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.ID)
	}

	type beneficiaryProbe struct {
		ID int `gorm:"column:id"`

		EmpCode         *string `gorm:"column:emp_code"`
		EmpName         *string `gorm:"column:emp_name"`
		EmpBankName     *string `gorm:"column:emp_bank_name"`
		EmpBankAccount  *string `gorm:"column:emp_bank_account"`
		EmpAssocAccount *string `gorm:"column:emp_assoc_account"`
		EmNit           *string `gorm:"column:emp_nit"`

		SupCode         *string `gorm:"column:sup_code"`
		SupName         *string `gorm:"column:sup_name"`
		SupBankName     *string `gorm:"column:sup_bank_name"`
		SupBankAccount  *string `gorm:"column:sup_bank_account"`
		SupAssocAccount *string `gorm:"column:sup_assoc_account"`
	}

	var probes []beneficiaryProbe
	if err := s.db.WithContext(ctx).
		Table("expense_requests AS er").
		Joins("LEFT JOIN employees e ON e.employee_sap_code = er.business_partners_id").
		Joins("LEFT JOIN suppliers s ON s.supplier_sap_code = er.business_partners_id").
		Where("er.id IN ?", ids).
		Select(`
			er.id AS id,

			e.employee_sap_code   AS emp_code,
			e.full_name           AS emp_name,
			e.bank_name           AS emp_bank_name,
			e.bank_account        AS emp_bank_account,
			e.associated_account  AS emp_assoc_account,

			s.supplier_sap_code   AS sup_code,
			s.supplier_name       AS sup_name,
			s.bank_name           AS sup_bank_name,
			s.bank_account        AS sup_bank_account,
			s.associated_account  AS sup_assoc_account
		`).
		Scan(&probes).Error; err != nil {
		return nil, total, fmt.Errorf("error resolviendo beneficiarios: %w", err)
	}

	idx := make(map[int]beneficiaryProbe, len(probes))
	for _, p := range probes {
		idx[p.ID] = p
	}

	for _, r := range rows {
		if p, ok := idx[r.ID]; ok {
			switch {
			case p.EmpCode != nil && *p.EmpCode != "":
				r.Beneficiary = &models.BeneficiaryDTO{
					Type:              "EMPLOYEE",
					Code:              *p.EmpCode,
					Nit:               coalesceStr(p.EmNit),
					Name:              coalesceStr(p.EmpName),
					BankName:          coalesceStr(p.EmpBankName),
					BankAccount:       coalesceStr(p.EmpBankAccount),
					AssociatedAccount: coalesceStr(p.EmpAssocAccount),
				}

			case p.SupCode != nil && *p.SupCode != "":
				r.Beneficiary = &models.BeneficiaryDTO{
					Type:              "SUPPLIER",
					Code:              *p.SupCode,
					Name:              coalesceStr(p.SupName),
					BankName:          coalesceStr(p.SupBankName),
					BankAccount:       coalesceStr(p.SupBankAccount),
					AssociatedAccount: coalesceStr(p.SupAssocAccount),
				}

			default:
				r.Beneficiary = nil
			}
		}
	}

	// 10) Adjuntar totales de la página (si corresponde)
	if err := s.attachTotalsForPage(ctx, rows); err != nil {
		return nil, total, fmt.Errorf("error adjuntando totales: %w", err)
	}

	return rows, total, nil
}

// ========================= BÚSQUEDA GLOBAL con alias y formatos de fecha ampliados =========================

func applyGlobalSearch(db *gorm.DB, tblAlias, tz, raw string) *gorm.DB {
	q := strings.TrimSpace(raw)
	if q == "" {
		return db
	}
	if tblAlias == "" {
		tblAlias = "expense_requests"
	}
	T := tblAlias
	like := "%" + strings.ToLower(q) + "%"

	direct := fmt.Sprintf(`
		LOWER(COALESCE(%[1]s.request_number, '')) ILIKE ? OR
		LOWER(COALESCE(%[1]s.title, '')) ILIKE ? OR
		LOWER(COALESCE(%[1]s.description, '')) ILIKE ? OR
		LOWER(COALESCE(%[1]s.jbpm_instance_state, '')) ILIKE ? OR
		LOWER(COALESCE(%[1]s.jbpm_definition_id, '')) ILIKE ? OR
		LOWER(COALESCE(%[1]s.jbpm_container_id, '')) ILIKE ? OR
		LOWER(COALESCE(%[1]s.task_name, '')) ILIKE ? OR
		LOWER(COALESCE(%[1]s.status, '')) ILIKE ? OR
		LOWER(COALESCE(%[1]s.expense_type, '')) ILIKE ? OR
		LOWER(COALESCE(%[1]s.flow_state, '')) ILIKE ? OR
		CAST(%[1]s.amount AS TEXT) ILIKE ? OR

		-- register_date en 4 formatos
		to_char(%[1]s.register_date AT TIME ZONE ?, 'YYYY-MM-DD HH24:MI') ILIKE ? OR
		to_char(%[1]s.register_date AT TIME ZONE ?, 'YYYY-MM-DD') ILIKE ? OR
		to_char(%[1]s.register_date AT TIME ZONE ?, 'DD/MM/YYYY') ILIKE ? OR
		to_char(%[1]s.register_date AT TIME ZONE ?, 'DD-MM-YYYY') ILIKE ? OR

		-- due_date en 4 formatos
		to_char(%[1]s.due_date AT TIME ZONE ?, 'YYYY-MM-DD HH24:MI') ILIKE ? OR
		to_char(%[1]s.due_date AT TIME ZONE ?, 'YYYY-MM-DD') ILIKE ? OR
		to_char(%[1]s.due_date AT TIME ZONE ?, 'DD/MM/YYYY') ILIKE ? OR
		to_char(%[1]s.due_date AT TIME ZONE ?, 'DD-MM-YYYY') ILIKE ? OR

		-- rendition_date en 4 formatos
		to_char(%[1]s.rendition_date AT TIME ZONE ?, 'YYYY-MM-DD HH24:MI') ILIKE ? OR
		to_char(%[1]s.rendition_date AT TIME ZONE ?, 'YYYY-MM-DD') ILIKE ? OR
		to_char(%[1]s.rendition_date AT TIME ZONE ?, 'DD/MM/YYYY') ILIKE ? OR
		to_char(%[1]s.rendition_date AT TIME ZONE ?, 'DD-MM-YYYY') ILIKE ?
	`, T)

	empExists := fmt.Sprintf(`
		EXISTS (
		  SELECT 1 FROM employees e
		  WHERE e.id = %[1]s.employee_id
		    AND (
		      LOWER(COALESCE(e.full_name,'')) ILIKE ? OR
		      LOWER(COALESCE(e.employee_sap_code,'')) ILIKE ? OR
		      LOWER(COALESCE(e.identification_number,'')) ILIKE ?
		    )
		)
	`, T)

	empByBPExists := fmt.Sprintf(`
		EXISTS (
		  SELECT 1 FROM employees e2
		  WHERE e2.employee_sap_code = %[1]s.business_partners_id
		    AND (
		      LOWER(COALESCE(e2.full_name,'')) ILIKE ? OR
		      LOWER(COALESCE(e2.employee_sap_code,'')) ILIKE ?
		    )
		)
	`, T)

	cliExists := fmt.Sprintf(`
		EXISTS (
		  SELECT 1 FROM sap_customers c
		  WHERE (c.id = %[1]s.client_id OR c.customer_sap_code = %[1]s.business_partners_id)
		    AND (
		      LOWER(COALESCE(c.customer_name,'')) ILIKE ? OR
		      LOWER(COALESCE(c.customer_trade_name,'')) ILIKE ? OR
		      LOWER(COALESCE(c.customer_sap_code,'')) ILIKE ? OR
		      LOWER(COALESCE(c.identification_number,'')) ILIKE ?
		    )
		)
	`, T)

	projExists := fmt.Sprintf(`
		EXISTS (
		  SELECT 1 FROM projects p
		  WHERE p.id = %[1]s.project_id
		    AND (
		      LOWER(COALESCE(p.name,'')) ILIKE ? OR
		      LOWER(COALESCE(p.code,'')) ILIKE ? OR
		      LOWER(COALESCE(p.u_clien_nom,'')) ILIKE ? OR
		      LOWER(COALESCE(p.u_clien_code,'')) ILIKE ?
		    )
		)
	`, T)

	ownerExists := fmt.Sprintf(`
		EXISTS (
		  SELECT 1 FROM usuario uo
		  WHERE uo.id = %[1]s.usuario_owner_id
		    AND (LOWER(COALESCE(uo.nombre_completo,'')) ILIKE ? OR LOWER(COALESCE(uo.username,'')) ILIKE ?)
		)
	`, T)

	asignadoExists := fmt.Sprintf(`
		EXISTS (
		  SELECT 1 FROM usuario ua
		  WHERE ua.id = %[1]s.usuario_asignado_id
		    AND (LOWER(COALESCE(ua.nombre_completo,'')) ILIKE ? OR LOWER(COALESCE(ua.username,'')) ILIKE ?)
		)
	`, T)

	statusExists := fmt.Sprintf(`
    EXISTS (
      SELECT 1 FROM estados_solicitudes rs
      WHERE rs.id = %[1]s.request_status_id
        AND (
			LOWER(COALESCE(rs.orden,'')) ILIKE ? OR
			rs.id::text ILIKE ?
           )
    	)
	`, T)

	groupExists := fmt.Sprintf(`
		EXISTS (
		  SELECT 1 FROM grupos g
		  WHERE g.id = %[1]s.group_id
		    AND LOWER(COALESCE(g.nombre,'')) ILIKE ?
		)
	`, T)

	paymentTypeExists := fmt.Sprintf(`
		EXISTS (
		  SELECT 1 FROM payment_type pt
		  WHERE pt.id = %[1]s.payment_type_id
		    AND (LOWER(COALESCE(pt.name,'')) ILIKE ? OR LOWER(COALESCE(pt.sap_code,'')) ILIKE ?)
		)
	`, T)

	requestTypeExists := fmt.Sprintf(`
		EXISTS (
		  SELECT 1 FROM request_type rt
		  WHERE rt.id = %[1]s.request_type_id
		    AND LOWER(COALESCE(rt.name,'')) ILIKE ?
		)
	`, T)

	currencyExists := fmt.Sprintf(`
		EXISTS (
		  SELECT 1 FROM currency_type ct
		  WHERE ct.id = %[1]s.currency_type_id
		    AND (LOWER(COALESCE(ct.curr_code,'')) ILIKE ? OR LOWER(COALESCE(ct.curr_name,'')) ILIKE ?)
		)
	`, T)

	priorityExists := fmt.Sprintf(`
		EXISTS (
		  SELECT 1 FROM priority pr
		  WHERE pr.id = %[1]s.priority_id
		    AND LOWER(COALESCE(pr."level",'')) ILIKE ?
		)
	`, T)

	evExists := fmt.Sprintf(`
    EXISTS (
      SELECT 1
      FROM expense_request_events eve
      WHERE LOWER(eve.request_number) = LOWER(%[1]s.request_number)
        AND (
          LOWER(COALESCE(eve.task_name,'')) ILIKE ? OR
          LOWER(COALESCE(eve."comment",'')) ILIKE ?
        )
    )
`, T)

	rendExists := fmt.Sprintf(`
		EXISTS (
		  SELECT 1
		  FROM rendicion_cabecera rc
		  WHERE LOWER(rc.request_number) = LOWER(%[1]s.request_number)
		    AND (
		      LOWER(COALESCE(rc.rendicion_number,'')) ILIKE ? OR
		      to_char(rc.register_date AT TIME ZONE ?, 'YYYY-MM-DD HH24:MI') ILIKE ? OR
		      to_char(rc.register_date AT TIME ZONE ?, 'YYYY-MM-DD') ILIKE ?
		    )
		)
	`, T)

	desExists := fmt.Sprintf(`
		EXISTS (
		  SELECT 1
		  FROM disbursements d
		  WHERE d.expense_request_id = %[1]s.id
		    AND (
		      LOWER(COALESCE(d.accounting_entry_number,'')) ILIKE ? OR
		      LOWER(COALESCE(d.payment_doc_number,'')) ILIKE ? OR
		      to_char(d.sap_disbursements_date AT TIME ZONE ?, 'YYYY-MM-DD HH24:MI') ILIKE ? OR
		      to_char(d.sap_disbursements_date AT TIME ZONE ?, 'YYYY-MM-DD') ILIKE ?
		    )
		)
	`, T)

	whereSQL := "(" + direct + ") OR " +
		empExists + " OR " + empByBPExists + " OR " +
		cliExists + " OR " +
		projExists + " OR " +
		ownerExists + " OR " + asignadoExists + " OR " +
		statusExists + " OR " + groupExists + " OR " +
		paymentTypeExists + " OR " + requestTypeExists + " OR " + currencyExists + " OR " + priorityExists + " OR " +
		evExists + " OR " +
		rendExists + " OR " +
		desExists

	return db.Where(
		whereSQL,
		// direct: 11 LIKEs de campos simples
		like, like, like, like, like, like, like, like, like, like, like,

		// register_date (4 formatos)
		tz, like, tz, like, tz, like, tz, like,

		// due_date (4 formatos)
		tz, like, tz, like, tz, like, tz, like,

		// rendition_date (4 formatos)
		tz, like, tz, like, tz, like, tz, like,

		// empExists (3)
		like, like, like,

		// empByBPExists (2)
		like, like,

		// cliExists (4)
		like, like, like, like,

		// projExists (4)
		like, like, like, like,

		// ownerExists (2)
		like, like,

		// asignadoExists (2)
		like, like,

		// statusExists (2)  <-- antes eran 3
		like, like,

		// groupExists (1)
		like,

		// paymentTypeExists (2)
		like, like,

		// requestTypeExists (1)
		like,

		// currencyExists (2)
		like, like,

		// priorityExists (1)
		like,

		// evExists (2)  <-- antes eran 3
		like, like,

		// rendExists (5)
		like, tz, like, tz, like,

		// desExists (6)
		like, like, tz, like, tz, like,
	)
}

// ---------------- util local ----------------

func coalesceStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// Total dinámico simple (sin alias)
func (s *RequestRepository) GetTotalWithFilters(filters map[string]interface{}) (float64, error) {
	var total float64
	var qb strings.Builder

	qb.WriteString("SELECT COALESCE(SUM(amount), 0) AS total FROM expense_requests")

	var conditions []string
	var values []interface{}

	for field, value := range filters {
		conditions = append(conditions, fmt.Sprintf("%s = ?", field))
		values = append(values, value)
	}

	if len(conditions) > 0 {
		qb.WriteString(" WHERE " + strings.Join(conditions, " AND "))
	}

	if err := s.db.Raw(qb.String(), values...).Scan(&total).Error; err != nil {
		return 0, fmt.Errorf("failed to execute query: %w", err)
	}
	return total, nil
}
