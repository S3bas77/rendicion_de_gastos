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

type ExpenseRequestModificationHandler struct {
	svc *application.ExpenseRequestModificationService
}

func NewExpenseRequestModificationHandler(svc *application.ExpenseRequestModificationService) *ExpenseRequestModificationHandler {
	return &ExpenseRequestModificationHandler{svc: svc}
}

// Create godoc
// @Summary Crear modificación de solicitud de gasto
// @Tags ExpenseRequestModifications
// @Accept  json
// @Produce  json
// @Param body body models.ExpenseRequestModification true "Datos de la modificación"
// @Success 201 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /expense/expense-request-modifications [post]
func (h *ExpenseRequestModificationHandler) Create(w http.ResponseWriter, r *http.Request) {
	var data models.ExpenseRequestModification
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		logger.Log.WithError(err).Error("Cuerpo inválido")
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
// @Summary Actualizar modificación de solicitud
// @Tags ExpenseRequestModifications
// @Accept  json
// @Produce  json
// @Param id path int true "ID de la modificación"
// @Param body body models.ExpenseRequestModification true "Datos actualizados"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /expense/expense-request-modifications/{id} [put]
func (h *ExpenseRequestModificationHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	var data models.ExpenseRequestModification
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
// @Summary Eliminar modificación de solicitud
// @Tags ExpenseRequestModifications
// @Produce  json
// @Param id path int true "ID de la modificación"
// @Success 204 {object} utils.SuccessResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /expense/expense-request-modifications/{id} [delete]
func (h *ExpenseRequestModificationHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := h.svc.Delete(r.Context(), uint(id)); err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Error al eliminar", err.Error())
		return
	}
	utils.RespondJSON(w, http.StatusNoContent, "Eliminado correctamente", nil)
}

// GetByID godoc
// @Summary Obtener modificación por ID
// @Tags ExpenseRequestModifications
// @Produce  json
// @Param id path int true "ID de la modificación"
// @Success 200 {object} utils.SuccessResponse
// @Failure 404 {object} utils.ErrorResponse
// @Router /expense/expense-request-modifications/{id} [get]
func (h *ExpenseRequestModificationHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	result, err := h.svc.GetByID(r.Context(), uint(id))
	if err != nil {
		utils.RespondError(w, http.StatusNotFound, "No encontrado", err.Error())
		return
	}
	utils.RespondJSON(w, http.StatusOK, "Consulta exitosa", result)
}

// GetAll godoc
// @Summary Listar modificaciones con filtros y paginación
// @Tags ExpenseRequestModifications
// @Produce  json
// @Param id query int false "Filtrar por ID"
// @Param expense_request_id query int false "Filtrar por ID de solicitud"
// @Param modification_type query string false "Tipo de modificación"
// @Param field_modified query string false "Campo modificado"
// @Param old_value query string false "Valor anterior"
// @Param new_value query string false "Nuevo valor"
// @Param modified_by query string false "Usuario que modificó"
// @Param created_at__gte query string false "Desde fecha de creación (YYYY-MM-DD)"
// @Param created_at__lte query string false "Hasta fecha de creación (YYYY-MM-DD)"
// @Param page query int false "Número de página"
// @Param pageSize query int false "Tamaño de página"
// @Param sortBy query string false "Campo de ordenamiento"
// @Param sortDesc query bool false "Orden descendente"
// @Success 200 {object} utils.SuccessResponse
// @Failure 404 {object} utils.ErrorResponse
// @Router /expense/expense-request-modifications [get]
func (h *ExpenseRequestModificationHandler) GetAll(w http.ResponseWriter, r *http.Request) {

	fieldMap := map[string]filter.FieldType{
		"id":                 filter.Integer,
		"expense_request_id": filter.Integer,
		"modification_type":  filter.String,
		"field_modified":     filter.String,
		"old_value":          filter.String,
		"new_value":          filter.String,
		"modified_by":        filter.String,
		"created_at":         filter.Date,
		"updated_at":         filter.Date,
	}

	filters := filter.ParseFiltersFromRequestExtra(r, fieldMap)
	pagination := filter.NewPaginationFromRequest(r, "id")

	results, total, err := h.svc.ListAll(context.Background(), filters, pagination)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Error listando", err.Error())
		return
	}

	data := map[string]interface{}{
		"items": results,
		"total": total,
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "Listado exitoso", data))
}
