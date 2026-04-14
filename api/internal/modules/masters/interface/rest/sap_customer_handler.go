package rest

import (
	"encoding/json"
	"net/http"
	"strconv"

	usecase "GoTest/internal/modules/masters/application/usecase"
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/utils"

	"github.com/go-chi/chi/v5"
	"github.com/sirupsen/logrus"
)

type SapCustomerHandler struct {
	Service *usecase.SapCustomerService
}

func NewSapCustomerHandler(service *usecase.SapCustomerService) *SapCustomerHandler {
	return &SapCustomerHandler{Service: service}
}

// Create godoc
// @Summary     Crear cliente SAP
// @Tags        SapCustomer
// @Accept      json
// @Produce     json
// @Param       data  body      models.SapCustomer  true  "Datos del cliente"
// @Success     201   {object}  utils.SuccessResponse
// @Failure     400   {object}  utils.ErrorResponse
// @Failure     500   {object}  utils.ErrorResponse
// @Router      /masters/customers [post]
func (h *SapCustomerHandler) Create(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var c models.SapCustomer

	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		logrus.WithField("func", "Create").Error(err)
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "JSON inválido", []utils.ErrorDetail{
			{Field: "body", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	if err := h.Service.Create(&c); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Create", "error": err}).Error("Error creando cliente")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error creando cliente", []utils.ErrorDetail{
			{Field: "create", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}

	logrus.WithFields(logrus.Fields{"func": "Create", "id": c.ID}).Info("Cliente creado exitosamente")
	w.WriteHeader(http.StatusCreated)
	w.Write(utils.JSONResponse(http.StatusCreated, true, "Cliente creado exitosamente", c))
}

// GetByID godoc
// @Summary     Obtener cliente SAP por ID
// @Tags        SapCustomer
// @Produce     json
// @Param       id  path      int  true  "ID del cliente"
// @Success     200 {object}  utils.SuccessResponse
// @Failure     400 {object}  utils.ErrorResponse
// @Failure     404 {object}  utils.ErrorResponse
// @Router      /masters/customers/{id} [get]
func (h *SapCustomerHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "id")

	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		logrus.WithField("func", "GetByID").Error(err)
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	result, err := h.Service.GetByID(uint(id))
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "GetByID", "id": id, "error": err}).Error("Cliente no encontrado")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Cliente no encontrado", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})), http.StatusNotFound)
		return
	}

	logrus.WithField("func", "GetByID").Info("Cliente encontrado")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Cliente encontrado", result))
}

// Update godoc
// @Summary     Actualizar cliente SAP
// @Tags        SapCustomer
// @Accept      json
// @Produce     json
// @Param       id    path      int                  true  "ID del cliente"
// @Param       data  body      models.SapCustomer   true  "Datos del cliente"
// @Success     200   {object}  utils.SuccessResponse
// @Failure     400   {object}  utils.ErrorResponse
// @Failure     500   {object}  utils.ErrorResponse
// @Router      /masters/customers/{id} [put]
func (h *SapCustomerHandler) Update(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "id")

	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		logrus.WithField("func", "Update").Error(err)
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	var c models.SapCustomer
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		logrus.WithField("func", "Update").Error(err)
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "JSON inválido", []utils.ErrorDetail{
			{Field: "body", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	c.ID = int(id)
	if err := h.Service.UpdateByID(&c); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Update", "id": id, "error": err}).Error("Error actualizando cliente")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error actualizando cliente", []utils.ErrorDetail{
			{Field: "update", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}

	logrus.WithField("func", "Update").Info("Cliente actualizado correctamente")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Cliente actualizado correctamente", c))
}

// Delete godoc
// @Summary     Eliminar cliente SAP
// @Tags        SapCustomer
// @Produce     json
// @Param       id  path      int  true  "ID del cliente"
// @Success     200 {object}  utils.SuccessResponse
// @Failure     400 {object}  utils.ErrorResponse
// @Failure     404 {object}  utils.ErrorResponse
// @Failure     500 {object}  utils.ErrorResponse
// @Router      /masters/customers/{id} [delete]
func (h *SapCustomerHandler) Delete(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	// Verificar si existe
	_, err = h.Service.GetByID(uint(id))
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Cliente no encontrado", []utils.ErrorDetail{
			{Field: "id", Message: "No se encontró el cliente con ese ID"},
		})), http.StatusNotFound)
		return
	}

	if err := h.Service.DeleteByID(uint(id)); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error eliminando cliente", []utils.ErrorDetail{
			{Field: "delete", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "Cliente eliminado correctamente", map[string]uint{"id": uint(id)}))
}

// List godoc
// @Summary     Listar clientes SAP
// @Tags        SapCustomer
// @Produce     json
// @Success     200 {object}  utils.SuccessResponse
// @Failure     500 {object}  utils.ErrorResponse
// @Router      /masters/customers [get]
func (h *SapCustomerHandler) List(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	query := r.URL.Query()
	status := query.Get("status")
	list, err := h.Service.List(status)
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "List", "error": err}).Error("Error listando clientes")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error listando clientes", []utils.ErrorDetail{
			{Field: "list", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}
	logrus.WithFields(logrus.Fields{"func": "List", "cantidad": len(list)}).Info("Clientes listados exitosamente")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Clientes listados exitosamente", list))
}
