package rest

import (
	"GoTest/internal/ctxkeys"
	"GoTest/internal/modules/adm/application/usecase"
	"GoTest/internal/modules/adm/domain/models"
	mastersapplication "GoTest/internal/modules/masters/application/usecase"
	"GoTest/internal/utils"
	"GoTest/internal/utils/filter"
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/sirupsen/logrus"
)

type modelSolicitud = models.ExpenseRequest

type RequestHandler struct {
	SolicitudService *usecase.RequestService
	Desembolso       *mastersapplication.ExpenseDisbursementService
}

func NewSolicitudHandler(service *usecase.RequestService, desembolso *mastersapplication.ExpenseDisbursementService) *RequestHandler {
	return &RequestHandler{
		SolicitudService: service,
		Desembolso:       desembolso}
}

// Create godoc
// @Summary     Crear solicitud
// @Tags        Solicitudes
// @Accept      json
// @Produce     json
// @Param       ExpenseRequest  body      models.ExpenseRequest  true  "Datos de la solicitud"
// @Success     201   {object}  utils.SuccessResponse
// @Failure     400   {object}  utils.ErrorResponse
// @Failure     500   {object}  utils.ErrorResponse
// @Router      /admin/solicitudes [post]
func (h *RequestHandler) Create(w http.ResponseWriter, r *http.Request) {
	code := r.Header.Get("x-code")

	w.Header().Set("Content-Type", "application/json")

	var solicitud modelSolicitud
	if err := json.NewDecoder(r.Body).Decode(&solicitud); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Create", "error": "JSON inválido"}).Error("Error al crear solicitud")
		utils.RespondError(w, http.StatusBadRequest, "JSON inválido", err.Error())
		return
	}

	if ok, err := utils.ValidateStruct(solicitud); !ok {
		utils.RespondErrorList(w, http.StatusBadRequest, "Validación fallida", err)
		return
	}

	err := h.SolicitudService.Create(&solicitud, code)
	if err.ErrorApp {
		logrus.WithFields(logrus.Fields{"func": "Create", "error": err.Message}).Error("Error al crear solicitud")
		utils.RespondError(w, http.StatusBadRequest, err.Message, err.Description)
		return
	}
	logrus.WithFields(logrus.Fields{"func": "Create", "id": solicitud.ID}).Info("Solicitud creada exitosamente")
	utils.RespondJSON(w, http.StatusOK, "Solicitud creada exitosamente", solicitud)
}
func (h *RequestHandler) Update(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "Update", "error": "ID inválido"}).Error("Error al actualizar solicitud")
		utils.RespondError(w, http.StatusBadRequest, "ID inválido", err.Error())
		return
	}

	var solicitud modelSolicitud
	if err := json.NewDecoder(r.Body).Decode(&solicitud); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Update", "error": "JSON inválido"}).Error("Error al actualizar solicitud")
		utils.RespondError(w, http.StatusBadRequest, "JSON inválido", err.Error())
		return
	}

	solicitud.ID = id
	errUp := h.SolicitudService.UpdateByID(&solicitud)
	if errUp.ErrorApp {
		logrus.WithFields(logrus.Fields{"func": "Update", "error": errUp.Message}).Error("Error al actualizar solicitud")
		utils.RespondError(w, http.StatusBadRequest, errUp.Message, errUp.Description)
		return
	}
	logrus.WithFields(logrus.Fields{"func": "Update", "id": solicitud.ID}).Info("Solicitud actualizada exitosamente")
	utils.RespondJSON(w, http.StatusOK, "Solicitud actualizada exitosamente", solicitud)
}

func (h *RequestHandler) UpdateMap(w http.ResponseWriter, r *http.Request) {
	// Obtener el ID del parámetro en la URL
	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "Update", "error": "ID inválido"}).Error("Error al actualizar solicitud")
		utils.RespondError(w, http.StatusBadRequest, "ID inválido", err.Error())
		return
	}

	// Decodificar el cuerpo de la solicitud en un mapa
	var dataTask map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&dataTask); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Update", "error": "JSON inválido"}).Error("Error al actualizar solicitud")
		utils.RespondError(w, http.StatusBadRequest, "JSON inválido", err.Error())
		return
	}

	// Obtener la solicitud existente de la base de datos
	solicitud, err := h.SolicitudService.GetByID(uint(id))
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "Update", "error": "Solicitud no encontrada"}).Error("Error al obtener solicitud")
		utils.RespondError(w, http.StatusNotFound, "Solicitud no encontrada", err.Error())
		return
	}

	// Construir el mapa de actualizaciones
	updates := map[string]interface{}{}

	// Filtrar solo los campos que están presentes en el JSON recibido (dataTask)
	for key, value := range dataTask {
		updates[key] = value
	}

	// Si no hay campos para actualizar, devolver un error
	if len(updates) == 0 {
		utils.RespondError(w, http.StatusBadRequest, "No se proporcionaron cambios para actualizar", "")
		return
	}

	// Realizar la actualización en la base de datos
	errUp := h.SolicitudService.UpdateByIDMap(solicitud, updates)
	if errUp.ErrorApp {
		logrus.WithFields(logrus.Fields{"func": "Update", "error": errUp.Message}).Error("Error al actualizar solicitud")
		utils.RespondError(w, http.StatusBadRequest, errUp.Message, errUp.Description)
		return
	}

	// Registrar el éxito de la operación
	logrus.WithFields(logrus.Fields{"func": "Update", "id": solicitud.ID}).Info("Solicitud actualizada exitosamente")

	// Enviar una respuesta exitosa con la solicitud actualizada
	utils.RespondJSON(w, http.StatusOK, "Solicitud actualizada exitosamente", solicitud)
}

// GetAll godoc
// @Summary     Listar solicitudes paginadas
// @Tags        Solicitudes
// @Produce     json
// @Param       page         query    int     false  "Número de página"
// @Param       pageSize     query    int     false  "Tamaño de página"
// @Param       x-tipoSolicitud header string true   "Tipo de solicitud (Reembolsable, NoReembolsable, etc.)"
// @Success     200  {object}  utils.SuccessResponse
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /admin/solicitudes [get]
func (h *RequestHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	query := r.URL.Query()
	page, _ := strconv.Atoi(query.Get("page"))
	if page <= 0 {
		page = 1
	}
	pageSize, _ := strconv.Atoi(query.Get("pageSize"))
	if pageSize <= 0 {
		pageSize = 10
	}

	tipoSolicitud := r.Header.Get("x-tipoSolicitud")
	if tipoSolicitud == "" {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "Header x-tipoSolicitud es requerido", []utils.ErrorDetail{
			{Field: "x-tipoSolicitud", Message: "Debe indicar un tipo de solicitud"},
		})), http.StatusBadRequest)
		return
	}

	resultado, err := h.SolicitudService.GetAll(page, pageSize, tipoSolicitud)
	if err.ErrorApp == true {
		logrus.WithFields(logrus.Fields{"func": "GetAll", "error": err.Message}).Error("Error listando solicitudes")
		http.Error(w, string(utils.JSONError(err.Status, "Error listando solicitudes", err)), err.Status)
		return
	}

	logrus.WithFields(logrus.Fields{"func": "GetAll", "cantidad": len(resultado.Data)}).Info("Listado exitoso")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Listado exitoso", resultado))
}

// GetByID godoc
// @Summary     Obtener solicitud por ID
// @Tags        Solicitudes
// @Produce     json
// @Param       id  path      int  true  "ID de la solicitud"
// @Success     200 {object}  utils.SuccessResponse
// @Failure     400 {object}  utils.ErrorResponse
// @Failure     404 {object}  utils.ErrorResponse
// @Router      /admin/solicitudes/{id} [get]
func (h *RequestHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "id")

	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "GetByID", "error": err}).Error("ID inválido")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	result, err2 := h.SolicitudService.GetByID(uint(id))
	if err2 != nil {
		logrus.WithFields(logrus.Fields{"func": "GetByID", "error": err2}).Error("No se encontró la solicitud")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Solicitud no encontrada", []utils.ErrorDetail{
			{Field: "id", Message: err2.Error()},
		})), http.StatusNotFound)
		return
	}

	logrus.WithFields(logrus.Fields{"func": "GetByID", "id": id}).Info("Solicitud encontrada")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Solicitud encontrada", result))
}

// GetByGroup godoc
// @Summary     Obtener solicitud por tipo de solicitud y grupo
// @Tags        Solicitudes
// @Produce     json
// @Param       page         query    int     false  "Número de página"
// @Param       pageSize     query    int     false  "Tamaño de página"
// @Param       x-tipoSolicitud  	header      string  true  "Tipo de la solicitud de la solicitud"
// @Param       x-groupId  			header      string  true  "grupo de la solicitud de la solicitud"
// @Success     200 {object}  utils.SuccessResponse
// @Failure     400 {object}  utils.ErrorResponse
// @Failure     404 {object}  utils.ErrorResponse
// @Router      /admin/solicitudes/grupo [get]
func (h *RequestHandler) GetByGroup(w http.ResponseWriter, r *http.Request) {

	query := r.URL.Query()
	page, _ := strconv.Atoi(query.Get("page"))
	if page <= 0 {
		page = 1
	}
	pageSize, _ := strconv.Atoi(query.Get("pageSize"))
	if pageSize <= 0 {
		pageSize = 10
	}

	tipoSolicitud := r.Header.Get("x-tipoSolicitud")
	if tipoSolicitud == "" {
		logrus.WithFields(logrus.Fields{"func": "GetByGroup", "error": "Debe indicar un tipo de solicitud"}).Error("Error obteniendo solicitudes por grupo")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", "Debe indicar un tipo de solicitud")
		return
	}

	groupIdStr := r.Header.Get("x-groupId")
	if groupIdStr == "" {
		logrus.WithFields(logrus.Fields{"func": "GetByGroup", "error": "Debe indicar un id de grupo"}).Error("Error obteniendo solicitudes por grupo")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", "Debe indicar un id de grupo")
		return
	}

	groupId, err := strconv.Atoi(groupIdStr)
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "GetByGroup", "error": "x-groupId debe ser un número entero"}).Error("Error obteniendo solicitudes por grupo")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", "x-groupId debe ser un número entero")
		return
	}

	resultado, erro := h.SolicitudService.GetByGroup(groupId, tipoSolicitud, page, pageSize)
	if erro.ErrorApp == true {
		logrus.WithFields(logrus.Fields{"func": "GetByGroup", "error": "Error listando solicitudes"}).Error("Error obteniendo solicitudes por grupo")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", "Error listando solicitudes")
		return
	}
	logrus.WithFields(logrus.Fields{"func": "GetByGroup", "cantidad": len(resultado.Data)}).Info("Listado exitoso")
	utils.RespondJSON(w, http.StatusOK, "Listado exitoso", resultado)
}

// GetByOwner godoc
// @Summary     Obtener solicitud por tipo de solicitud y propietario
// @Tags        Solicitudes
// @Produce     json
// @Param       page         query    int     false  "Número de página"
// @Param       pageSize     query    int     false  "Tamaño de página"
// @Param       x-tipoSolicitud  	header      string  true  "Tipo de la solicitud de la solicitud"
// @Param       x-owner				header      string  true  "Propietario de la solicitud de la solicitud"
// @Success     200 {object}  utils.SuccessResponse
// @Failure     400 {object}  utils.ErrorResponse
// @Failure     404 {object}  utils.ErrorResponse
// @Router      /admin/solicitudes/owner [get]
func (h *RequestHandler) GetByOwner(w http.ResponseWriter, r *http.Request) {

	query := r.URL.Query()
	page, _ := strconv.Atoi(query.Get("page"))
	if page <= 0 {
		page = 1
	}
	pageSize, _ := strconv.Atoi(query.Get("pageSize"))
	if pageSize <= 0 {
		pageSize = 10
	}

	tipoSolicitud := r.Header.Get("x-tipoSolicitud")
	if tipoSolicitud == "" {
		logrus.WithFields(logrus.Fields{"func": "GetByOwner", "error": "Debe indicar un tipo de solicitud"}).Error("Error obteniendo solicitudes por grupo")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", "Debe indicar un tipo de solicitud")
		return
	}

	owner := r.Header.Get("x-owner")
	if owner == "" {
		logrus.WithFields(logrus.Fields{"func": "GetByOwner", "error": "Debe indicar x-owner"}).Error("Error obteniendo solicitudes por grupo")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", "Debe indicar Debe indicar x-owner")
		return
	}

	resultado, erro := h.SolicitudService.GetByOwner(owner, tipoSolicitud, page, pageSize)
	if erro.ErrorApp == true {
		logrus.WithFields(logrus.Fields{"func": "GetByOwner", "error": "Error listando solicitudes"}).Error("Error obteniendo solicitudes por grupo")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", "Error listando solicitudes")
		return
	}
	logrus.WithFields(logrus.Fields{"func": "GetByOwner", "cantidad": len(resultado.Data)}).Info("Listado exitoso")
	utils.RespondJSON(w, http.StatusOK, "Listado exitoso", resultado)
}

// GetByRequestNumber godoc
// @Summary     Obtener solicitud por requestNumber
// @Tags        Solicitudes
// @Produce     json
// @Param       requestNumber  path      string  true  "Request Number"
// @Success     200 {object}  utils.SuccessResponse
// @Failure     400 {object}  utils.ErrorResponse
// @Failure     404 {object}  utils.ErrorResponse
// @Router      /admin/solicitudes/requestNumber/{requestNumber} [get]
func (h *RequestHandler) GetByRequestNumber(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	requestNumber := chi.URLParam(r, "requestNumber")

	/*id, err := strconv.ParseUint(idParam, 10, 32)
	  if err != nil {
	  	logrus.WithFields(logrus.Fields{"func": "GetByID", "error": err}).Error("ID inválido")
	  	http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", []utils.ErrorDetail{
	  		{Field: "id", Message: err.Error()},
	  	})), http.StatusBadRequest)
	  	return
	  }*/

	result, err2 := h.SolicitudService.GetByRequestNumber(requestNumber)
	if err2 != nil {
		logrus.WithFields(logrus.Fields{"func": "GetByID", "error": err2}).Error("No se encontró la solicitud")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Solicitud no encontrada", []utils.ErrorDetail{
			{Field: "id", Message: err2.Error()},
		})), http.StatusNotFound)
		return
	}

	logrus.WithFields(logrus.Fields{"func": "GetByRequestNumber", "id": requestNumber}).Info("Solicitud encontrada")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Solicitud encontrada", result))
}

// GetAsignation godoc
// @Summary     Obtener solicitud por tipo de solicitud y usuario asignado
// @Tags        Solicitudes
// @Produce     json
// @Param       page         query    int     false  "Número de página"
// @Param       pageSize     query    int     false  "Tamaño de página"
// @Param       x-tipoSolicitud  	header      string  true  "Tipo de la solicitud de la solicitud"
// @Param       x-user-asigned		header      string  true  "Usuario asignado a la solicitud"
// @Param       x-status-id  		header      string  true  "Estado de la solicitud"
// @Success 200 {object} utils.SuccessResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router      /admin/solicitudes/asigned [get]
func (h *RequestHandler) GetAsignation(w http.ResponseWriter, r *http.Request) {

	query := r.URL.Query()
	page, _ := strconv.Atoi(query.Get("page"))
	if page <= 0 {
		page = 1
	}
	pageSize, _ := strconv.Atoi(query.Get("pageSize"))
	if pageSize <= 0 {
		pageSize = 10
	}

	tipoSolicitud := r.Header.Get("x-tipoSolicitud")
	if tipoSolicitud == "" {
		logrus.WithFields(logrus.Fields{"func": "GetAsignation", "error": "Debe indicar un tipo de solicitud"}).Error("Error obteniendo solicitudes")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", "Debe indicar un tipo de solicitud")
		return
	}

	userAsigned := r.Header.Get("x-user-asigned")
	if userAsigned == "" {
		logrus.WithFields(logrus.Fields{"func": "GetAsignation", "error": "Debe indicar x-user-asigned"}).Error("Error obteniendo solicitudes")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", "Debe indicar Debe indicar x-user-asigned")
		return
	}
	statusIdStr := r.Header.Get("x-status-id")
	if statusIdStr == "" {
		logrus.WithFields(logrus.Fields{"func": "GetAsignation", "error": "Debe indicar x-status-id"}).Error("Error obteniendo solicitudes")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", "Debe indicar x-status-id")
		return
	}

	statusId, err := strconv.Atoi(statusIdStr)
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "GetAsignation", "error": "x-status-id debe ser un número entero"}).Error("Error obteniendo solicitudes")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", "x-status-id debe ser un número entero")
		return
	}

	resultado, erro := h.SolicitudService.GetAsignation(statusId, userAsigned, tipoSolicitud, page, pageSize)
	if erro.ErrorApp == true {
		logrus.WithFields(logrus.Fields{"func": "GetAsignation", "error": "Error listando solicitudes"}).Error("Error obteniendo solicitudes")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", "Error listando solicitudes")
		return
	}
	logrus.WithFields(logrus.Fields{"func": "GetAsignation", "cantidad": len(resultado.Data)}).Info("Listado exitoso")
	utils.RespondJSON(w, http.StatusOK, "Listado exitoso", resultado)
}

// GetAllPaginado godoc
// @Summary Lista solicitudes de gasto paginadas
// @Description Obtiene todas las solicitudes de gasto con filtros y paginación
// @Tags        Solicitudes
// @Accept      json
// @Produce     json
// @Param       filters     query string false "Filtros (title__like=foo&amount__gte=100)"
// @Param       page        query int    false "Número de página (>=1)"
// @Param       page_size   query int    false "Tamaño de página"
// @Param       sortBy      query string false "Campo de orden (id, register_date, amount, etc.)"
// @Param       sortDesc    query bool   false "true=desc, false=asc"
// @Param       tz          query string false "Zona horaria (por ej. America/La_Paz)"
// @Param       events_action_event   query string false "Filtrar por action_event de eventos (p.ej. completed)"
// @Param       events_task_name__in  query string false "CSV de task_name (se comparan en minúsculas)"
// @Success     200 {object} utils.SuccessResponse
// @Failure     500 {object} utils.ErrorResponse
// @Router      /admin/solicitudes/all [get]
func (h *RequestHandler) GetAllExpenseRequestsPaginated(w http.ResponseWriter, r *http.Request) {
	// 0) Config base
	fieldMap := map[string]filter.FieldType{
		"id":                        filter.Integer,
		"business_unit_id":          filter.Integer,
		"register_date":             filter.Date,
		"task_name":                 filter.String,
		"process_instance_id":       filter.Integer,
		"request_number":            filter.String,
		"jbpm_process_id":           filter.Integer,
		"jbpm_task_id":              filter.Integer,
		"jbpm_definition_id":        filter.String,
		"jbpm_container_id":         filter.String,
		"jbpm_instance_state":       filter.String,
		"request_status_id":         filter.Integer,
		"group_id":                  filter.Integer,
		"employee_id":               filter.String,
		"business_partners_id":      filter.String,
		"business_partners_account": filter.String,
		"amount":                    filter.Float,
		"currency_type":             filter.String,
		"payment_type_id":           filter.Integer,
		"request_type_id":           filter.Integer,
		"expense_type":              filter.String,
		"rendition_date":            filter.Date,
		"due_date":                  filter.Date,
		"priority":                  filter.String,
		"title":                     filter.String,
		"description":               filter.String,
		"client_id":                 filter.Integer,
		"requesting_client_id":      filter.Integer,
		"project_id":                filter.String,
		"practical_area_id":         filter.Integer,
		"responsible_project_id":    filter.Integer,
		"owner":                     filter.String,
		"asigned_to":                filter.String,
		"status":                    filter.String,
		"user_created":              filter.String,
		"user_updated":              filter.String,
		"date_created":              filter.Date,
		"date_updated":              filter.Date,
		"has_disbursements":         filter.Boolean,
		"usuario_asignado_id":       filter.Integer, // ER
		"usuario_owner_id":          filter.Integer,
		"is_reembolso":              filter.Boolean,

		"desembolso_subflow_state_id": filter.Integer,
		"flow_state":                  filter.String,
	}

	// 1) Filtros y paginación
	filtersList := filter.ParseFiltersFromRequestExtra(r, fieldMap)

	// Búsqueda global (?q=)
	if q := strings.TrimSpace(r.URL.Query().Get("q")); q != "" {
		filtersList = append(filtersList, filter.FieldSearch{
			Field:    "__global",
			Operator: "glike",
			Type:     filter.String,
			Value:    q,
		})
	}

	// Paginación y sort: permite override con sortField/sortOrder del front
	pagination := filter.NewPaginationFromRequest(r, "id", fieldMap)
	if sf := strings.TrimSpace(r.URL.Query().Get("sortBy")); sf != "" {
		pagination.SortBy = sf
	}
	if so := strings.TrimSpace(r.URL.Query().Get("sortOrder")); so != "" {
		if so == "1" || strings.EqualFold(so, "asc") {
			pagination.SortDesc = false
		} else {
			pagination.SortDesc = true
		}
	}
	if pagination.SortBy == "" {
		pagination.SortBy = "register_date"
		pagination.SortDesc = true
	}

	// 2) Contexto: TZ, IncludeTotals
	includeTotals := strings.EqualFold(r.URL.Query().Get("include_totals"), "true") ||
		strings.EqualFold(r.URL.Query().Get("mode"), "report")

	type totalsKey struct{}
	ctx := r.Context()
	ctx = context.WithValue(ctx, totalsKey{}, includeTotals)
	tz := r.URL.Query().Get("tz")
	if tz == "" {
		tz = "America/La_Paz"
	}
	ctx = ctxkeys.WithTZ(ctx, tz)

	// 2.1) Filtros de eventos (historico por eventos)
	// 2.1) Filtros de eventos (histórico por eventos)
	ef := &utils.EventsFilter{}

	// --- 2.1.1) action_event (uno o varios)
	// Prioridad para lista explícita: events_action_event__in=completed,observed
	var eventsParam string
	if v := strings.TrimSpace(r.URL.Query().Get("events_action_event__in")); v != "" {
		eventsParam = v
	} else if v := strings.TrimSpace(r.URL.Query().Get("events_action_event")); v != "" {
		// un solo valor legacy
		eventsParam = v
	} else if v := strings.TrimSpace(r.URL.Query().Get("action_event")); v != "" {
		// alias legacy
		eventsParam = v
	}

	if eventsParam != "" {
		parts := strings.Split(eventsParam, ",")
		for _, p := range parts {
			p = strings.ToLower(strings.TrimSpace(p))
			if p == "" {
				continue
			}
			ef.ActionEvents = append(ef.ActionEvents, p)
		}
	}

	// Compatibilidad: si solo vino un valor, también poblamos ActionEvent
	if len(ef.ActionEvents) == 1 {
		ef.ActionEvent = ef.ActionEvents[0]
	}

	// --- 2.1.2) task_name (lista CSV)
	var tasksParam string
	if v := strings.TrimSpace(r.URL.Query().Get("events_task_name__in")); v != "" {
		tasksParam = v
	} else if v := strings.TrimSpace(r.URL.Query().Get("taskNames")); v != "" {
		tasksParam = v
	}
	if tasksParam != "" {
		parts := strings.Split(tasksParam, ",")
		for _, p := range parts {
			p = strings.ToLower(strings.TrimSpace(p))
			if p != "" {
				ef.TaskNames = append(ef.TaskNames, p)
			}
		}
	}

	// 2.2) Usuario asignado para eventos:
	// prioridad: events_usuario_asignado_id -> usuario_asignado_id (si hay filtros de eventos)
	var eveUserID *int
	if s := strings.TrimSpace(r.URL.Query().Get("events_usuario_asignado_id")); s != "" {
		if n, err := strconv.Atoi(s); err == nil && n > 0 {
			eveUserID = &n
		}
	}
	// Si hay filtros de eventos y NO vino el explícito, intenta mover el genérico
	hasEventParams := len(ef.ActionEvents) > 0 || ef.ActionEvent != "" || len(ef.TaskNames) > 0
	if hasEventParams && eveUserID == nil {
		// Busca y quita usuario_asignado_id de filtersList (para que NO filtre por ER)
		clean := make([]filter.FieldSearch, 0, len(filtersList))
		for _, f := range filtersList {
			if strings.EqualFold(f.Field, "usuario_asignado_id") {
				switch v := f.Value.(type) {
				case int:
					eveUserID = &v
				case int32:
					x := int(v)
					eveUserID = &x
				case int64:
					x := int(v)
					eveUserID = &x
				case float64:
					x := int(v)
					eveUserID = &x
				case string:
					if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
						eveUserID = &n
					}
				default:
					// ignora
				}
				// no lo agregues a clean
				continue
			}
			clean = append(clean, f)
		}
		filtersList = clean
	}
	if eveUserID != nil {
		ef.UsuarioAsignadoID = eveUserID // esto será usado en el EXISTS(eve...) del repo
	}

	if hasEventParams {
		ctx = utils.WithEventsFilter(ctx, ef)
	}

	// 2.3) Rango de fechas: fi/ff o fromDate/toDate
	dateField := strings.TrimSpace(r.URL.Query().Get("date_field"))
	if dateField == "" {
		dateField = "register_date"
	}
	fi := strings.TrimSpace(r.URL.Query().Get("fi"))
	ff := strings.TrimSpace(r.URL.Query().Get("ff"))
	fromDate := strings.TrimSpace(r.URL.Query().Get("fromDate"))
	toDate := strings.TrimSpace(r.URL.Query().Get("toDate"))

	loc, errLoc := time.LoadLocation(tz)
	if errLoc != nil {
		loc = time.UTC
	}
	setDateRange := func(startUTC, endUTC time.Time) {
		dr := utils.DateRange{
			Field:    dateField,
			StartUTC: startUTC,
			EndUTC:   endUTC,
			HasRange: true,
		}
		ctx = utils.WithDateRange(ctx, dr)
	}
	switch {
	case fi != "" && ff != "":
		startLocal, err1 := time.ParseInLocation("2006-01-02", fi, loc)
		endLocal, err2 := time.ParseInLocation("2006-01-02", ff, loc)
		if err1 == nil && err2 == nil {
			setDateRange(startLocal.UTC(), endLocal.Add(24*time.Hour).UTC())
		}
	case fromDate != "" && toDate != "":
		parseAny := func(s string) (time.Time, bool) {
			layouts := []string{
				time.RFC3339,
				"2006-01-02T15:04:05",
				"2006-01-02 15:04:05",
				"2006-01-02",
			}
			for _, ly := range layouts {
				if t, err := time.ParseInLocation(ly, s, loc); err == nil {
					return t, true
				}
			}
			return time.Time{}, false
		}
		if a, okA := parseAny(fromDate); okA {
			if b, okB := parseAny(toDate); okB {
				setDateRange(a.UTC(), b.UTC())
			}
		}
	}

	// 3) Servicio principal
	results, err := h.SolicitudService.ListAll(ctx, filtersList, pagination)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Error al listar solicitudes de gasto", err.Error())
		return
	}

	// 4) Enriquecimiento opcional de desembolsos
	/*
		if filter.HasField(filtersList, "has_disbursements", "true") {
			logger := logrus.New()
			logger.WithField("func", "GetAllExpenseRequestsPaginated").
				Info("Obteniendo desembolsos (último por solicitud)")

			for i := range results.Data {
				req := results.Data[i]
				filtrosDesembolsos := []filter.FieldSearch{
					{Field: "expense_request_id", Value: req.ID, Type: filter.Integer, Operator: filter.OpEQ},
				}

				lista, _, derr := h.Desembolso.ListAll(
					ctx,
					filtrosDesembolsos,
					filter.Pagination{Page: 1, PageSize: 1, SortBy: "created_at", SortDesc: true},
				)
				if derr != nil {
					logger.WithFields(logrus.Fields{
						"func":    "GetAllExpenseRequestsPaginated",
						"req_id":  req.ID,
						"status":  derr.Status,
						"message": derr.Message,
					}).Warnf("No se pudo obtener desembolso para req %d: %s", req.ID, derr.Description)
					continue
				}
				if len(lista) > 0 {
					results.Data[i].ExpenseDisbursement = lista[0]
				}
			}
		}*/

	// 5) Respuesta
	w.Write(utils.JSONResponse(http.StatusOK, true, "Listado exitoso", results))
}

func (h *RequestHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	traceId := r.Header.Get("x-trace-id")
	ctx = context.WithValue(ctx, "traceId", traceId)
	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		logrus.WithFields(logrus.Fields{"trace-id": traceId, "func": "Delete", "error": "ID inválido"}).Error("Error al eliminar solicitud")
		utils.RespondError(w, http.StatusBadRequest, "ID inválido", err.Error())
		return
	}

	errUp := h.SolicitudService.UpdateStatusDelete(id)
	if errUp.ErrorApp {
		logrus.WithFields(logrus.Fields{"trace-id": traceId, "func": "Delete", "error": errUp.Message}).Error("Error al eliminar solicitud")
		utils.RespondError(w, http.StatusBadRequest, errUp.Message, errUp.Description)
		return
	}
	logrus.WithFields(logrus.Fields{"trace-id": traceId, "func": "Delete", "id": id}).Info("Solicitud eliminada exitosamente")
	utils.RespondJSON(w, http.StatusOK, "Solicitud actualizada exitosamente", id)
}
