package rest

import (
	application "GoTest/internal/modules/masters/application/usecase"
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/utils/filter"
	"context"
	"encoding/json"
	"net/http"

	"GoTest/internal/config"
	"GoTest/internal/utils"

	"github.com/go-chi/chi/v5"
	"github.com/sirupsen/logrus"
)

type modelSubflowState = models.SubflowState

type SubflowStateHandler struct {
	Service *application.SubflowStateService
	Config  *config.Config
}

func NewSubflowStateHandler(service *application.SubflowStateService, cfg *config.Config) *SubflowStateHandler {
	return &SubflowStateHandler{Service: service, Config: cfg}
}

// Create godoc
// @Summary     Crear estado de subflujo
// @Tags        SubflowStates
// @Accept      json
// @Produce     json
// @Param       data  body      modelSubflowState  true  "Datos del estado de subflujo"
// @Success     201   {object}  utils.SuccessResponse
// @Failure     400   {object}  utils.ErrorResponse
// @Failure     500   {object}  utils.ErrorResponse
// @Router      /masters/subflowstates [post]
func (h *SubflowStateHandler) Create(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var state modelSubflowState
	if err := json.NewDecoder(r.Body).Decode(&state); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "Request inválido", []utils.ErrorDetail{
			{Field: "body", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	if ok, err := utils.ValidateStruct(state); !ok {
		utils.RespondErrorList(w, http.StatusBadRequest, "Validación fallida", err)
		return
	}

	if err := h.Service.Create(&state); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Create", "error": err}).Error("Error creando estado de subflujo")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error creando estado de subflujo", []utils.ErrorDetail{
			{Field: "create", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	utils.RespondJSON(w, http.StatusCreated, "Estado de subflujo creado exitosamente", state)
}

// List godoc
// @Summary     Listar todos los estados de subflujo
// @Tags        SubflowStates
// @Produce     json
// @Success     200  {object}  utils.SuccessResponse
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /masters/subflowstates [get]
func (h *SubflowStateHandler) List(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	list, err := h.Service.List("")
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "List", "error": err}).Error("Error listando estados de subflujo")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error listando estados de subflujo", []utils.ErrorDetail{
			{Field: "list", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}
	utils.RespondJSON(w, http.StatusOK, "Estados de subflujo encontrados", list)
}

// GetByID godoc
// @Summary     Obtener estado de subflujo por ID
// @Tags        SubflowStates
// @Produce     json
// @Param       id   path      uint  true  "ID del estado de subflujo"
// @Success     200  {object}  utils.SuccessResponse
// @Failure     400  {object}  utils.ErrorResponse
// @Failure     404  {object}  utils.ErrorResponse
// @Router      /masters/subflowstates/{id} [get]
func (h *SubflowStateHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "id")
	id, err := utils.ParseUintParam(idParam)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	state, err := h.Service.GetByID(id)
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "GetByID", "error": err}).Error("No encontrado")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Estado de subflujo no encontrado", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})), http.StatusNotFound)
		return
	}

	utils.RespondJSON(w, http.StatusOK, "Estado de subflujo encontrado", state)
}

// Update godoc
// @Summary     Actualizar estado de subflujo
// @Tags        SubflowStates
// @Accept      json
// @Produce     json
// @Param       id   path      uint  true  "ID del estado de subflujo"
// @Param       data body      modelSubflowState  true  "Datos actualizados del estado de subflujo"
// @Success     200  {object}  utils.SuccessResponse
// @Failure     400  {object}  utils.ErrorResponse
// @Failure     404  {object}  utils.ErrorResponse
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /masters/subflowstates/{id} [put]
func (h *SubflowStateHandler) Update(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "id")
	id, err := utils.ParseUintParam(idParam)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	var state modelSubflowState
	if err := json.NewDecoder(r.Body).Decode(&state); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "Datos inválidos", []utils.ErrorDetail{
			{Field: "body", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	// Llamada al servicio para actualizar el estado de subflujo
	state.ID = uint(id)
	err = h.Service.UpdateByID(&state)
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "Update", "error": err}).Error("Error actualizando estado de subflujo")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error actualizando estado de subflujo", []utils.ErrorDetail{
			{Field: "update", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}

	utils.RespondJSON(w, http.StatusOK, "Estado de subflujo actualizado correctamente", state)
}

// Delete godoc
// @Summary     Eliminar estado de subflujo
// @Tags        SubflowStates
// @Produce     json
// @Param       id   path      uint  true  "ID del estado de subflujo"
// @Success     200  {object}  utils.SuccessResponse
// @Failure     400  {object}  utils.ErrorResponse
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /masters/subflowstates/{id} [delete]
func (h *SubflowStateHandler) Delete(w http.ResponseWriter, r *http.Request) {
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
		logrus.WithFields(logrus.Fields{"func": "Delete", "error": err}).Error("Error eliminando estado de subflujo")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error eliminando estado de subflujo", []utils.ErrorDetail{
			{Field: "delete", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}

	utils.RespondJSON(w, http.StatusOK, "Estado de subflujo eliminado correctamente", nil)
}

// ListAll godoc
// @Summary Listar estados de subflujo con filtros y paginación
// @Tags        SubflowStates
// @Produce     json
// @Param page query int false "Página"
// @Param pageSize query int false "Tamaño de página"
// @Param sortBy query string false "Campo para ordenar"
// @Param sortDesc query bool false "Orden descendente"
// @Param status query string false "Estado del subflujo"
// @Success 200 {object} utils.SuccessResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /masters/subflowstates/pagined [get]
func (h *SubflowStateHandler) ListAll(w http.ResponseWriter, r *http.Request) {
	// Map de campos permitidos para los filtros
	fieldMap := map[string]filter.FieldType{
		"id":             filter.Integer,
		"name":           filter.String,
		"status":         filter.String,
		"subflow":        filter.String,
		"next_state":     filter.Integer,
		"previous_state": filter.Integer,
		"user_created":   filter.String,
		"date_created":   filter.Date,
		"user_updated":   filter.String,
		"date_updated":   filter.Date,
	}

	// Parse filtros y paginación
	var filters []filter.FieldSearch = filter.ParseFiltersFromRequestExtra(r, fieldMap)
	pagination := filter.NewPaginationFromRequest(r, "id")

	// Llamada al servicio para obtener los resultados filtrados y paginados
	results, err := h.Service.ListAll(context.Background(), filters, pagination)
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "ListAll", "error": err}).Error("Error al listar estados de subflujo")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error al listar estados de subflujo", []utils.ErrorDetail{
			{Field: "list", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}

	// Construir respuesta
	utils.RespondJSON(w, http.StatusOK, "Estados de subflujo encontrados", results)
}
