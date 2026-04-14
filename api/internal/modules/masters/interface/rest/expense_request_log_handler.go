package rest

import (
	"GoTest/internal/logger"
	application "GoTest/internal/modules/masters/application/usecase"
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/utils"
	"GoTest/internal/utils/filter"

	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type ExpenseRequestLogHandler struct {
	svc *application.ExpenseRequestLogService
}

func NewExpenseRequestLogHandler(svc *application.ExpenseRequestLogService) *ExpenseRequestLogHandler {
	return &ExpenseRequestLogHandler{svc: svc}
}

// CreateExpenseRequestLog godoc
// @Summary Crear log de solicitud de gasto
// @Tags ExpenseRequestLog
// @Accept json
// @Produce json
// @Param request body models.ExpenseRequestLog true "Cuerpo del log"
// @Success 201 {object} map[string]interface{}
// @Failure 400,500 {object} map[string]interface{}
// @Router /expense-request-logs [post]
func (h *ExpenseRequestLogHandler) Create(w http.ResponseWriter, r *http.Request) {
	var data models.ExpenseRequestLog
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		logger.Log.WithError(err).Error("Invalid body")
		utils.RespondError(w, http.StatusBadRequest, "Cuerpo inválido", err.Error())
		return
	}
	if err := h.svc.Create(r.Context(), &data); err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Error al crear", err.Error())
		return
	}
	utils.RespondJSON(w, http.StatusCreated, "Creado exitosamente", data)
}

// UpdateExpenseRequestLog godoc
// @Summary Actualizar log
// @Tags ExpenseRequestLog
// @Accept json
// @Produce json
// @Param id path int true "ID del log"
// @Param request body models.ExpenseRequestLog true "Cuerpo actualizado"
// @Success 200 {object} map[string]interface{}
// @Failure 400,404,500 {object} map[string]interface{}
// @Router /expense-request-logs/{id} [put]
func (h *ExpenseRequestLogHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	var data models.ExpenseRequestLog
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Error al leer cuerpo", err.Error())
		return
	}
	data.ID = uint(id)
	if err := h.svc.Update(r.Context(), &data); err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Error al actualizar", err.Error())
		return
	}
	utils.RespondJSON(w, http.StatusOK, "Actualizado correctamente", data)
}

// DeleteExpenseRequestLog godoc
// @Summary Eliminar log
// @Tags ExpenseRequestLog
// @Produce json
// @Param id path int true "ID del log"
// @Success 204 {object} map[string]interface{}
// @Failure 404,500 {object} map[string]interface{}
// @Router /expense-request-logs/{id} [delete]
func (h *ExpenseRequestLogHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := h.svc.Delete(r.Context(), uint(id)); err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Error al eliminar", err.Error())
		return
	}
	utils.RespondJSON(w, http.StatusNoContent, "Eliminado correctamente", nil)
}

// GetExpenseRequestLogByID godoc
// @Summary Obtener log por ID
// @Tags ExpenseRequestLog
// @Produce json
// @Param id path int true "ID del log"
// @Success 200 {object} map[string]interface{}
// @Failure 404,500 {object} map[string]interface{}
// @Router /expense-request-logs/{id} [get]
func (h *ExpenseRequestLogHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	result, err := h.svc.GetByID(r.Context(), uint(id))
	if err != nil {
		utils.RespondError(w, http.StatusNotFound, "No encontrado", err.Error())
		return
	}
	utils.RespondJSON(w, http.StatusOK, "Consulta exitosa", result)
}

// GetAllExpenseRequestLogs godoc
// @Summary Listar logs con filtros y paginación
// @Tags ExpenseRequestLog
// @Produce json
// @Param page query int false "Número de página"
// @Param pageSize query int false "Tamaño de página"
// @Param sortBy query string false "Campo de ordenamiento"
// @Param sortDesc query bool false "Orden descendente"
// @Param expense_request_id query int false "ID solicitud de gasto"
// @Param action query string false "Acción"
// @Param performed_by query string false "Responsable"
// @Param created_at__gte query string false "Fecha mínima"
// @Param created_at__lte query string false "Fecha máxima"
// @Success 200 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /expense-request-logs [get]
func (h *ExpenseRequestLogHandler) GetAll(w http.ResponseWriter, r *http.Request) {

	// Campos permitidos
	fieldMap := map[string]filter.FieldType{
		"id":                 filter.Integer,
		"expense_request_id": filter.Integer,
		"action":             filter.String,
		"performed_by":       filter.String,
		"created_at":         filter.Date,
	}

	// Parse
	filters := filter.ParseFiltersFromRequestExtra(r, fieldMap)
	pagination := filter.NewPaginationFromRequest(r, "id")

	results, total, err := h.svc.ListAll(r.Context(), filters, pagination)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Error al listar", err.Error())
		return
	}

	data := map[string]interface{}{
		"items": results,
		"total": total,
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Listado exitoso", data))
}
