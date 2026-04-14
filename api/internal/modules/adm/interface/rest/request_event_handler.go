package rest

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/adm/application/usecase"
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/utils"
	"GoTest/internal/utils/filter"
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/sirupsen/logrus"
)

type modelExpenseRequestEvent = models.ExpenseRequestEvents

type ExpenseRequestEventHandler struct {
	Service *usecase.RequestEventService
	Config  *config.Config
}

func NewExpenseRequestEventHandler(service *usecase.RequestEventService, cfg *config.Config) *ExpenseRequestEventHandler {
	return &ExpenseRequestEventHandler{Service: service, Config: cfg}
}

// Create godoc
// @Summary     Crear un nuevo evento de solicitud de gasto
// @Tags        ExpenseRequestEvent
// @Accept      json
// @Produce     json
// @Param       event  body      modelExpenseRequestEvent  true  "Datos del evento de solicitud de gasto"
// @Success     201  {object}  utils.SuccessResponse
// @Failure     400  {object}  utils.ErrorResponse
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /admin/expenseRequestEvent [post]
func (h *ExpenseRequestEventHandler) Create(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var event modelExpenseRequestEvent
	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "JSON inválido", []utils.ErrorDetail{
			{Field: "body", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	if err := h.Service.Create(&event); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Create", "error": err}).Error("Error creando el evento de solicitud de gasto")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error creando el evento", nil)), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write(utils.JSONResponse(http.StatusCreated, true, "Evento de solicitud de gasto creado exitosamente", event))
}

// GetPendingByRequest godoc
// @Summary Obtener evento pendiente por número de solicitud
// @Description Devuelve el evento con action_event vacío (pendiente) para una solicitud dada
// @Tags ExpenseRequestEvent
// @Produce json
// @Param requestNumber path string true "Número de solicitud (request_number)"
// @Success 200 {object} utils.SuccessResponse
// @Failure 404 {object} utils.ErrorResponse
// @Router /admin/expenseRequestEvent/pending/{requestNumber} [get]
func (h *ExpenseRequestEventHandler) GetPendingByRequest(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	requestNumber := chi.URLParam(r, "requestNumber")
	if requestNumber == "" {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "requestNumber requerido", nil)), http.StatusBadRequest)
		return
	}

	event, err := h.Service.GetPendingByRequestNumber(requestNumber)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "No hay evento pendiente", []utils.ErrorDetail{
			{Field: "requestNumber", Message: err.Error()},
		})), http.StatusNotFound)
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "Evento pendiente encontrado", event))
}

// GetByID godoc
// @Summary     Obtener evento de solicitud de gasto por ID
// @Tags        ExpenseRequestEvent
// @Produce     json
// @Param       id  path      int  true  "ID del evento de solicitud de gasto"
// @Success     200  {object}  utils.SuccessResponse
// @Failure     400  {object}  utils.ErrorResponse
// @Failure     404  {object}  utils.ErrorResponse
// @Router      /admin/expenseRequestEvent/{id} [get]
func (h *ExpenseRequestEventHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	event, err := h.Service.GetByID(uint(id))
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Evento no encontrado", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})), http.StatusNotFound)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Evento encontrado", event))
}

// Update godoc
// @Summary     Actualizar evento de solicitud de gasto
// @Tags        ExpenseRequestEvent
// @Accept      json
// @Produce     json
// @Param       id   path      int                     true  "ID del evento de solicitud de gasto"
// @Param       event  body     modelExpenseRequestEvent true  "Datos a actualizar"
// @Success     200  {object}  utils.SuccessResponse
// @Failure     400  {object}  utils.ErrorResponse
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /admin/expenseRequestEvent/{id} [put]
func (h *ExpenseRequestEventHandler) Update(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	var event modelExpenseRequestEvent
	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "JSON inválido", []utils.ErrorDetail{
			{Field: "body", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	event.ID = uint(id)
	if err := h.Service.Update(&event); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error actualizando evento", []utils.ErrorDetail{
			{Field: "update", Message: "Evento no Actualizado"},
		})), http.StatusInternalServerError)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Evento actualizado correctamente", event))
}

// GetAllExpenseRequestsEventPaginated godoc
// @Summary Lista ExpenseRequestEvent de gasto paginadas
// @Description Obtiene todas las ExpenseRequestEvent de gasto con filtros dinámicos y paginación.
//
//	Se pueden aplicar filtros como ID, número de solicitud, tarea, estado, etc.
//	Los resultados se devuelven con la paginación configurada.
//
// @Tags        ExpenseRequestEvent
// @Accept      json
// @Produce     json
// @Param       filters query string false "Filtros dinámicos en formato JSON. Ejemplo: {\"field\": \"value\"}"
// @Param       page query int false "Número de página para la paginación. Valor por defecto es 1."
// @Param       page_size query int false "Tamaño de página. Valor por defecto es 10."
// @Success     200 {object} utils.SuccessResponse{data=[]models.ExpenseRequestEvents, total=int64} "Listado de ExpenseRequestEvent de gasto exitoso"
// @Failure     400 {object} utils.ErrorResponse "ExpenseRequestEvent mal formada (por ejemplo, parámetros incorrectos)"
// @Failure     500 {object} utils.ErrorResponse "Error interno al procesar la solicitud"
// @Router      /admin/expenseRequestEvent/all [get]
func (h *ExpenseRequestEventHandler) GetAllExpenseRequestsEventPaginated(w http.ResponseWriter, r *http.Request) {
	// Map de campos permitidos para filtrado
	fieldMap := map[string]filter.FieldType{
		"id":                filter.Integer,
		"request_number":    filter.String,
		"task_id":           filter.Integer,
		"task_name":         filter.String,
		"request_status_id": filter.Integer,
		"user_action":       filter.String,
		"action_event":      filter.String,
		"comment":           filter.String,
		"created_date":      filter.Date,
		"start_date":        filter.Date,
		"end_date":          filter.Date,
	}

	// Parse filtros y paginación
	filters := filter.ParseFiltersFromRequestExtra(r, fieldMap)
	pagination := filter.NewPaginationFromRequest(r, "id")

	results, err := h.Service.ListAll(context.Background(), filters, pagination)

	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Error al listar eventos de gasto", err.Error())
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "Listado exitoso", results))
}

type UpdatePresentationPayload struct {
	PlazoDias                  *string `json:"plazo_dias"`
	RegisterDatePresentationMB *string `json:"register_date_presentation_mb"` // ISO 8601 desde el front
}

// UpdatePresentation godoc
// @Summary     Actualizar campos de presentación (plazo_dias y register_date_presentation_mb) de un evento
// @Tags        ExpenseRequestEvent
// @Accept      json
// @Produce     json
// @Param       id   path      int  true  "ID del evento de solicitud de gasto"
// @Param       payload body   UpdatePresentationPayload true "Datos de presentación"
// @Success     200  {object}  utils.SuccessResponse
// @Failure     400  {object}  utils.ErrorResponse
// @Failure     404  {object}  utils.ErrorResponse
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /admin/expenseRequestEvent/{id}/presentation [put]
func (h *ExpenseRequestEventHandler) UpdatePresentation(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	var payload UpdatePresentationPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "JSON inválido", []utils.ErrorDetail{
			{Field: "body", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	// 1) Obtener el evento
	event, err := h.Service.GetByID(uint(id))
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Evento no encontrado", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})), http.StatusNotFound)
		return
	}

	// 2) Mapear campos si vinieron en el JSON
	if payload.PlazoDias != nil {
		event.PlazoDias = payload.PlazoDias
	}

	if payload.RegisterDatePresentationMB != nil && *payload.RegisterDatePresentationMB != "" {
		// Esperamos un ISO 8601 (new Date().toISOString() del front)
		t, err := time.Parse(time.RFC3339, *payload.RegisterDatePresentationMB)
		if err != nil {
			http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "Fecha inválida para register_date_presentation_mb", []utils.ErrorDetail{
				{Field: "register_date_presentation_mb", Message: err.Error()},
			})), http.StatusBadRequest)
			return
		}
		event.RegisterDatePresentationMB = &t
	}

	// 3) Guardar
	if err := h.Service.Update(event); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error actualizando campos de presentación", []utils.ErrorDetail{
			{Field: "update", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "Campos de presentación actualizados correctamente", event))
}
