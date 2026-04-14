package rest

import (
	application "GoTest/internal/modules/masters/application/usecase"
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/utils"
	"GoTest/internal/utils/filter"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
)

type ExpenseDisbursementHandler struct {
	svc *application.ExpenseDisbursementService
}

func NewExpenseDisbursementHandler(svc *application.ExpenseDisbursementService) *ExpenseDisbursementHandler {
	return &ExpenseDisbursementHandler{svc: svc}
}

// @Summary     Crear desembolso
// @Tags        ExpenseDisbursement
// @Accept      json
// @Produce     json
// @Param       data  body      models.ExpenseDisbursement  true  "Datos del desembolso"
// @Success     201   {object}  utils.SuccessResponse
// @Failure     400   {object}  utils.ErrorResponse
// @Failure     500   {object}  utils.ErrorResponse
// @Router      /expense/expense-disbursements [post]
func (h *ExpenseDisbursementHandler) Create(w http.ResponseWriter, r *http.Request) {
	var d models.ExpenseDisbursement
	var validate = validator.New()
	if err := json.NewDecoder(r.Body).Decode(&d); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Error de decodificación", err.Error())
		return
	}
	if err := validate.Struct(d); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Datos inválidos", err.Error())
		return
	}

	if err := h.svc.Create(r.Context(), &d); err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Error al crear", err.Error())
		return
	}

	utils.RespondJSON(w, http.StatusCreated, "Creado exitosamente", d)
}

// @Summary     Obtener desembolso por ID
// @Tags        ExpenseDisbursement
// @Produce     json
// @Param       id   path      int  true  "ID del desembolso"
// @Success     200  {object}  utils.SuccessResponse
// @Failure     404  {object}  utils.ErrorResponse
// @Router      /expense/expense-disbursements/{id} [get]
func (h *ExpenseDisbursementHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	result, err := h.svc.GetByID(r.Context(), uint(id))
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Error interno", err.Error())
		return
	}
	if result == nil {
		utils.RespondError(w, http.StatusNotFound, "No encontrado", "No existe ese desembolso")
		return
	}
	utils.RespondJSON(w, http.StatusOK, "Consulta exitosa", result)
}

// @Summary Listar desembolsos con filtros y paginación
// @Tags ExpenseDisbursement
// @Produce json
// @Param page query int false "Número de página (por defecto: 1)"
// @Param pageSize query int false "Cantidad de resultados por página (por defecto: 10)"
// @Param sortBy query string false "Campo para ordenar (por defecto: id)"
// @Param sortDesc query bool false "Orden descendente (true o false)"
// @Param id query int false "ID del desembolso"
// @Param expense_request_id query int false "ID de solicitud de gasto"
// @Param disbursement_date__gte query string false "Fecha de desembolso desde"
// @Param disbursement_date__lte query string false "Fecha de desembolso hasta"
// @Param scheduled_date__gte query string false "Fecha programada desde"
// @Param scheduled_date__lte query string false "Fecha programada hasta"
// @Param amount_disbursed__gte query number false "Monto mínimo desembolsado"
// @Param amount_disbursed__lte query number false "Monto máximo desembolsado"
// @Param currency_type query string false "Tipo de moneda"
// @Param disbursement_method query string false "Método de desembolso"
// @Param sap_transaction_code query string false "Código transacción SAP"
// @Param sap_response query string false "Respuesta SAP"
// @Param status query string false "Estado del desembolso"
// @Param registered_in_sap query bool false "Registrado en SAP"
// @Param accounting_reference query string false "Referencia contable"
// @Param bank_reference query string false "Referencia bancaria"
// @Param user_responsible query string false "Usuario responsable"
// @Param created_at__gte query string false "Creado desde"
// @Param created_at__lte query string false "Creado hasta"
// @Param updated_at__gte query string false "Actualizado desde"
// @Param updated_at__lte query string false "Actualizado hasta"
// @Success 200 {object} utils.SuccessResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /expense/expense-disbursements [get]
func (h *ExpenseDisbursementHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parámetros de paginación
	pagination := filter.NewPaginationFromRequest(r, "id")

	// Aquí defines los campos permitidos y su tipo
	fieldMap := map[string]filter.FieldType{
		"id":                   filter.Integer, // soporta búsqueda directa por ID
		"expense_request_id":   filter.Integer,
		"disbursement_date":    filter.Date,
		"scheduled_date":       filter.Date,
		"amount_disbursed":     filter.Float,
		"currency_type":        filter.String,
		"disbursement_method":  filter.String,
		"sap_transaction_code": filter.String,
		"sap_response":         filter.String,
		"status":               filter.String,
		"registered_in_sap":    filter.Boolean,
		"accounting_reference": filter.String,
		"bank_reference":       filter.String,
		"user_responsible":     filter.String,
		"created_at":           filter.Date,
		"updated_at":           filter.Date,
	}

	// Extrae de la URL los parámetros y construye los filtros
	var filters []filter.FieldSearch = filter.ParseFiltersFromRequestExtra(r, fieldMap)

	// Llamada al servicio
	results, total, err := h.svc.ListAll(ctx, filters, pagination)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Error listando", err.Message)
		return
	}

	data := map[string]interface{}{
		"items": results,
		"total": total,
	}

	//utils.RespondList(w, results, pagination.Page, pagination.PageSize, total)
	w.Write(utils.JSONResponse(http.StatusOK, true, "Listado exitoso", data))
}

// @Summary     Actualizar desembolso
// @Tags        ExpenseDisbursement
// @Accept      json
// @Produce     json
// @Param       id    path      int  true  "ID del desembolso"
// @Param       data  body      models.ExpenseDisbursement  true  "Datos del desembolso"
// @Success     200   {object}  utils.SuccessResponse
// @Failure     400   {object}  utils.ErrorResponse
// @Router      /expense/expense-disbursements/{id} [put]
func (h *ExpenseDisbursementHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))

	var d models.ExpenseDisbursement
	if err := json.NewDecoder(r.Body).Decode(&d); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Error de entrada", err.Error())
		return
	}
	d.ID = uint(id)
	d.UpdatedAt = time.Now()

	if err := h.svc.Update(r.Context(), &d); err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Error al actualizar", err.Error())
		return
	}
	utils.RespondJSON(w, http.StatusOK, "Actualizado exitosamente", d)
}

// @Summary     Eliminar desembolso
// @Tags        ExpenseDisbursement
// @Produce     json
// @Param       id  path      int  true  "ID del desembolso"
// @Success     204 {object}  utils.SuccessResponse
// @Failure     400 {object}  utils.ErrorResponse
// @Router      /expense/expense-disbursements/{id} [delete]
func (h *ExpenseDisbursementHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))

	if err := h.svc.Delete(r.Context(), uint(id)); err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Error al eliminar", err.Error())
		return
	}
	utils.RespondJSON(w, http.StatusNoContent, "Eliminado exitosamente", nil)
}
