package rest

import (
	"GoTest/internal/logger"
	application "GoTest/internal/modules/masters/application/usecase"
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/utils"
	"GoTest/internal/utils/filter"

	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type ExpenseRequestExecutionHandler struct {
	svc *application.ExpenseRequestExecutionService
}

func NewExpenseRequestExecutionHandler(svc *application.ExpenseRequestExecutionService) *ExpenseRequestExecutionHandler {
	return &ExpenseRequestExecutionHandler{svc: svc}
}

// Create godoc
// @Summary Crear ejecución de solicitud de gasto
// @Tags ExpenseRequestExecutions
// @Accept json
// @Produce json
// @Param request body models.ExpenseRequestExecution true "Cuerpo de la ejecución"
// @Success 201 {object} models.ExpenseRequestExecution
// @Failure 400 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /expense/expense-request-executions [post]
func (h *ExpenseRequestExecutionHandler) Create(w http.ResponseWriter, r *http.Request) {
	var data models.ExpenseRequestExecution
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

// Update godoc
// @Summary Actualizar ejecución
// @Tags ExpenseRequestExecutions
// @Accept json
// @Produce json
// @Param id path int true "ID de ejecución"
// @Param request body models.ExpenseRequestExecution true "Datos actualizados"
// @Success 200 {object} models.ExpenseRequestExecution
// @Failure 400 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /expense/expense-request-executions{id} [put]
func (h *ExpenseRequestExecutionHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	var data models.ExpenseRequestExecution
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

// Delete godoc
// @Summary Eliminar ejecución
// @Tags ExpenseRequestExecutions
// @Param id path int true "ID de ejecución"
// @Success 204 {string} string "No Content"
// @Failure 500 {object} utils.ErrorResponse
// @Router /expense/expense-request-executions/{id} [delete]
func (h *ExpenseRequestExecutionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := h.svc.Delete(r.Context(), uint(id)); err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Error al eliminar", err.Error())
		return
	}
	utils.RespondJSON(w, http.StatusNoContent, "Eliminado correctamente", nil)
}

// GetByID godoc
// @Summary Obtener ejecución por ID
// @Tags ExpenseRequestExecutions
// @Produce json
// @Param id path int true "ID de ejecución"
// @Success 200 {object} models.ExpenseRequestExecution
// @Failure 404 {object} utils.ErrorResponse
// @Router /expense/expense-request-executions/{id} [get]
func (h *ExpenseRequestExecutionHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	result, err := h.svc.GetByID(r.Context(), uint(id))
	if err != nil {
		utils.RespondError(w, http.StatusNotFound, "No encontrado", err.Error())
		return
	}
	utils.RespondJSON(w, http.StatusOK, "Consulta exitosa", result)
}

// GetAll godoc
// @Summary Listar ejecuciones con filtros y paginación
// @Tags ExpenseRequestExecutions
// @Produce json
// @Param page query int false "Página"
// @Param pageSize query int false "Tamaño de página"
// @Param sortBy query string false "Campo para ordenar"
// @Param sortDesc query bool false "Orden descendente"
// @Param id query int false "ID de ejecución"
// @Param execution_type query string false "Tipo de ejecución"
// @Param execution_status query string false "Estado de ejecución"
// @Param expense_request_id query int false "ID solicitud gasto"
// @Param registered query bool false "Registrado en SAP"
// @Param transaction_code_sap query string false "Código transacción SAP"
// @Param created_by query string false "Creado por"
// @Param scheduled_at__gte query string false "Fecha programada desde"
// @Param scheduled_at__lte query string false "Fecha programada hasta"
// @Param executed_at__gte query string false "Fecha ejecución desde"
// @Param executed_at__lte query string false "Fecha ejecución hasta"
// @Success 200 {object} utils.SuccessResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /expense/expense-request-executions [get]
func (h *ExpenseRequestExecutionHandler) GetAll(w http.ResponseWriter, r *http.Request) {

	// Map de campos permitidos
	fieldMap := map[string]filter.FieldType{
		"id":                   filter.Integer,
		"execution_type":       filter.String,
		"execution_status":     filter.String,
		"expense_request_id":   filter.Integer,
		"registered":           filter.Boolean,
		"transaction_code_sap": filter.String,
		"created_by":           filter.String,
		"scheduled_at":         filter.Date,
		"executed_at":          filter.Date,
	}

	// Parse filtros y paginación
	var filters []filter.FieldSearch = filter.ParseFiltersFromRequestExtra(r, fieldMap)
	pagination := filter.NewPaginationFromRequest(r, "id")

	results, total, err := h.svc.ListAll(context.Background(), filters, pagination)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Error al listar", err.Error())
		return
	}
	//utils.RespondList(w, results, total, pagination)
	data := map[string]interface{}{
		"items": results,
		"total": total,
	}

	//utils.RespondList(w, results, pagination.Page, pagination.PageSize, total)
	w.Write(utils.JSONResponse(http.StatusOK, true, "Listado exitoso", data))
}
