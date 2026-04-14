package rest

import (
	"GoTest/internal/ctxkeys"
	"GoTest/internal/modules/adm/domain/models"
	application "GoTest/internal/modules/masters/application/usecase"
	"GoTest/internal/utils/filter"
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"GoTest/internal/config"
	"GoTest/internal/utils"

	"github.com/go-chi/chi/v5"
	"github.com/sirupsen/logrus"
)

type modelDisbursement = models.Disbursement

type DisbursementHandler struct {
	Service *application.DisbursementService
	Config  *config.Config
}

func NewDisbursementHandler(service *application.DisbursementService, cfg *config.Config) *DisbursementHandler {
	return &DisbursementHandler{Service: service, Config: cfg}
}

// Create godoc
// @Summary     Crear desembolso
// @Tags        Disbursements
// @Accept      json
// @Produce     json
// @Param       data  body      modelDisbursement  true  "Datos del desembolso"
// @Success     201   {object}  utils.SuccessResponse
// @Failure     400   {object}  utils.ErrorResponse
// @Failure     500   {object}  utils.ErrorResponse
// @Router      /masters/disbursements [post]
func (h *DisbursementHandler) Create(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var disbursement modelDisbursement
	if err := json.NewDecoder(r.Body).Decode(&disbursement); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "Request inválido", []utils.ErrorDetail{
			{Field: "body", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	/*if ok, err := utils.ValidateStruct(disbursement); !ok {
		utils.RespondErrorList(w, http.StatusBadRequest, "Validación fallida", err)
		return
	}*/
	if err := h.Service.Create(&disbursement); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Create", "error": err}).Error("Error creando desembolso")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error creando desembolso", []utils.ErrorDetail{
			{Field: "create", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	utils.RespondJSON(w, http.StatusCreated, "Desembolso creado exitosamente", disbursement)
}

// List godoc
// @Summary     Listar todos los desembolsos
// @Tags        Disbursements
// @Produce     json
// @Success     200  {object}  utils.SuccessResponse
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /masters/disbursements [get]
func (h *DisbursementHandler) List(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	list, err := h.Service.List("")
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "List", "error": err}).Error("Error listando desembolsos")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error listando desembolsos", []utils.ErrorDetail{
			{Field: "list", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}
	utils.RespondJSON(w, http.StatusOK, "Desembolsos encontrados", list)
}

// GetByID godoc
// @Summary     Obtener desembolso por ID
// @Tags        Disbursements
// @Produce     json
// @Param       id   path      uint  true  "ID del desembolso"
// @Success     200  {object}  utils.SuccessResponse
// @Failure     400  {object}  utils.ErrorResponse
// @Failure     404  {object}  utils.ErrorResponse
// @Router      /masters/disbursements/{id} [get]
func (h *DisbursementHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "id")
	id, err := utils.ParseUintParam(idParam)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	disbursement, err := h.Service.GetByID(id)
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "GetByID", "error": err}).Error("No encontrado")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Desembolso no encontrado", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})), http.StatusNotFound)
		return
	}
	utils.RespondJSON(w, http.StatusOK, "Desembolso encontrado", disbursement)
}

// Update godoc
// @Summary     Actualizar desembolso
// @Tags        Disbursements
// @Accept      json
// @Produce     json
// @Param       id   path      uint  true  "ID del desembolso"
// @Param       data body      modelDisbursement  true  "Datos actualizados del desembolso"
// @Success     200  {object}  utils.SuccessResponse
// @Failure     400  {object}  utils.ErrorResponse
// @Failure     404  {object}  utils.ErrorResponse
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /masters/disbursements/{id} [put]
func (h *DisbursementHandler) Update(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "id")
	id, err := utils.ParseUintParam(idParam)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	var disbursement modelDisbursement
	if err := json.NewDecoder(r.Body).Decode(&disbursement); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "Datos inválidos", []utils.ErrorDetail{
			{Field: "body", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	// Llamada al servicio para actualizar el desembolso
	disbursement.ID = uint(id)
	err = h.Service.UpdateByID(&disbursement)
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "Update", "error": err}).Error("Error actualizando desembolso")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error actualizando desembolso", []utils.ErrorDetail{
			{Field: "update", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}

	utils.RespondJSON(w, http.StatusOK, "Desembolso actualizado correctamente", disbursement)
}

// Delete godoc
// @Summary     Eliminar desembolso
// @Tags        Disbursements
// @Produce     json
// @Param       id   path      uint  true  "ID del desembolso"
// @Success     200  {object}  utils.SuccessResponse
// @Failure     400  {object}  utils.ErrorResponse
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /masters/disbursements/{id} [delete]
func (h *DisbursementHandler) Delete(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "id")
	id, err := utils.ParseUintParam(idParam)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	if err := h.Service.DeleteByID(id); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Delete", "error": err}).Error("Error eliminando desembolso")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error eliminando desembolso", []utils.ErrorDetail{
			{Field: "delete", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}

	utils.RespondJSON(w, http.StatusOK, "Desembolso eliminado correctamente", nil)
}

// ListAll godoc
// @Summary Listar desembolsos con filtros y paginación
// @Tags        Disbursements
// @Produce     json
// @Param page query int false "Página"
// @Param pageSize query int false "Tamaño de página"
// @Param sortBy query string false "Campo para ordenar"
// @Param sortDesc query bool false "Orden descendente"
// @Param status query string false "Estado del desembolso"
// @Param q query string false "Búsqueda global (doc:, id:, req:, pagado:, fecha_pago:, creado:, actualizado: o texto libre)"
// @Router /masters/disbursements/pagined [get]
// DisbursementHandler.ListAll
func (h *DisbursementHandler) ListAll(w http.ResponseWriter, r *http.Request) {
	vals := r.URL.Query()
	qRaw := strings.TrimSpace(vals.Get("q"))

	// Asegura sortBy calificado
	if sb := strings.TrimSpace(vals.Get("sortBy")); sb == "" || sb == "id" {
		vals.Set("sortBy", "disbursements.id")
	} else if !strings.Contains(sb, ".") {
		vals.Set("sortBy", "disbursements."+sb)
	}
	r.URL.RawQuery = vals.Encode()

	fieldMap := map[string]filter.FieldType{
		"id":                      filter.Integer,
		"expense_request_id":      filter.Integer,
		"subflow_state_id":        filter.Integer,
		"bank_payment":            filter.Boolean,
		"bank_payment_date":       filter.Date,
		"canceled":                filter.Boolean,
		"status":                  filter.String,
		"usuario_asignado_id":     filter.Integer,
		"payment_doc_number":      filter.String,
		"accounting_entry_number": filter.String,
		"expense_type":            filter.String,
		"user_created":            filter.String,
		"date_created":            filter.Date,
		"user_updated":            filter.String,
		"date_updated":            filter.Date,

		// expuestos de la solicitud (si corresponde)
		"req.request_number": filter.String,
		"req.title":          filter.String,
		"req.description":    filter.String,
	}

	filters := filter.ParseFiltersFromRequestExtra(r, fieldMap)
	pagination := filter.NewPaginationFromRequest(r, "disbursements.id")

	// Califica campos base a disbursements.*
	for i := range filters {
		if !strings.Contains(filters[i].Field, ".") && !strings.HasPrefix(filters[i].Field, "req.") {
			filters[i].Field = "disbursements." + filters[i].Field
		}
	}

	// Guarda q en contexto
	ctx := context.WithValue(r.Context(), ctxkeys.DisbursementQ, qRaw)

	results, err := h.Service.ListAll(ctx, filters, pagination)
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "ListAll", "error": err}).Error("Error al listar desembolsos")
		http.Error(
			w,
			string(utils.JSONErrorResponse(
				http.StatusInternalServerError,
				"Error al listar desembolsos",
				[]utils.ErrorDetail{{Field: "list", Message: err.Error()}},
			)),
			http.StatusInternalServerError,
		)
		return
	}

	utils.RespondJSON(w, http.StatusOK, "Listado exitoso", results)
}
