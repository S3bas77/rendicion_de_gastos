package rest

import (
	"encoding/json"
	"net/http"

	"GoTest/internal/config"
	application "GoTest/internal/modules/masters/application/usecase"
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/utils"

	"github.com/go-chi/chi/v5"
	"github.com/sirupsen/logrus"
)

type modelBusinessPartner = models.BusinessPartner

type BusinessPartnerHandler struct {
	Service *application.BusinessPartnerService
	Config  *config.Config
}

func NewBusinessPartnerHandler(service *application.BusinessPartnerService, cfg *config.Config) *BusinessPartnerHandler {
	return &BusinessPartnerHandler{Service: service, Config: cfg}
}

// Create godoc
// @Summary     Crear business partners
// @Tags        BusinessPartners
// @Accept      json
// @Produce     json
// @Param       data  body      modelBusinessPartner  true  "Datos de business partners"
// @Success     201   {object}  utils.SuccessResponse
// @Failure     400   {object}  utils.ErrorResponse
// @Failure     500   {object}  utils.ErrorResponse
// @Router      /masters/business-partners [post]
func (h *BusinessPartnerHandler) Create(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var bp modelBusinessPartner
	if err := json.NewDecoder(r.Body).Decode(&bp); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "Request inválido", []utils.ErrorDetail{
			{Field: "body", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	if err := h.Service.Create(&bp); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Create", "error": err}).Error("Error creando")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error creando", []utils.ErrorDetail{
			{Field: "create", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write(utils.JSONResponse(http.StatusCreated, true, "Creado exitosamente", bp))
}

// List godoc
// @Summary     Listar todos los business partners
// @Tags        BusinessPartners
// @Produce     json
// @Success     200  {object}  utils.SuccessResponse
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /masters/business-partners [get]
func (h *BusinessPartnerHandler) Listar(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	list, err := h.Service.List()
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "Listar", "error": err}).Error("Error listando socios de negocio")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error listando socios de negocio", []utils.ErrorDetail{
			{Field: "list", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Socios de negocios encontrados", list))
}

func (h *BusinessPartnerHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "id")
	id, err := utils.ParseUintParam(idParam)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	bp, err := h.Service.GetByID(id)
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "GetByID", "error": err}).Error("No encontrado")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "No encontrado", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})), http.StatusNotFound)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Encontrado", bp))
}

/* func (h *BusinessPartnerHandler) Update(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "id")
	id, err := utils.ParseUintParam(idParam)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	var bp modelBusinessPartner
	if err := json.NewDecoder(r.Body).Decode(&bp); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "Request inválido", []utils.ErrorDetail{
			{Field: "body", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	bp.ID = id
	if err := h.Service.UpdateByID(&bp); err != nil {
		logrus.WithFields(logrus.Fields{"func": "UpdateByID", "error": err}).Error("Error actualizando")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error actualizando", []utils.ErrorDetail{
			{Field: "update", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Actualizado correctamente", bp))
} */

func (h *BusinessPartnerHandler) Delete(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "id")
	id, err := utils.ParseUintParam(idParam)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	// Validar existencia
	_, err = h.Service.GetByID(id)
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "DeleteByID", "error": err}).Warn("Registro no encontrado")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Registro no encontrado", []utils.ErrorDetail{
			{Field: "id", Message: "El business partner con ese ID no existe"},
		})), http.StatusNotFound)
		return
	}

	// Ejecutar eliminación
	if err := h.Service.DeleteByID(id); err != nil {
		logrus.WithFields(logrus.Fields{"func": "DeleteByID", "error": err}).Error("Error eliminando")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error eliminando", []utils.ErrorDetail{
			{Field: "delete", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}

	logrus.WithFields(logrus.Fields{"func": "DeleteByID", "id": id}).Info("Eliminado correctamente")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Eliminado correctamente", map[string]uint{"id": id}))
}
