package rest

import (
	usecase "GoTest/internal/modules/masters/application/usecase"
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/utils"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/sirupsen/logrus"
)

type StatusRequestHandler struct {
	Service *usecase.StatusRequestService
}

func NewStatusRequestHandler(service *usecase.StatusRequestService) *StatusRequestHandler {
	return &StatusRequestHandler{Service: service}
}

// Create godoc
// @Summary     Crear estado de solicitud
// @Tags        StatusRequest
// @Accept      json
// @Produce     json
// @Param       data  body      models.StatusRequest  true  "Datos del estado"
// @Success     201   {object}  utils.SuccessResponse
// @Failure     400   {object}  utils.ErrorResponse
// @Failure     500   {object}  utils.ErrorResponse
// @Router      /masters/status-requests [post]
func (h *StatusRequestHandler) Create(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var sr models.StatusRequest
	if err := json.NewDecoder(r.Body).Decode(&sr); err != nil {
		logrus.WithField("func", "Create").Error(err)
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "JSON inválido", []utils.ErrorDetail{
			{Field: "body", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	if err := h.Service.Create(&sr); err != nil {
		logrus.WithField("func", "Create").Error(err)
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error creando estado", []utils.ErrorDetail{
			{Field: "create", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}

	logrus.WithField("func", "Create").Info("Estado creado exitosamente")
	w.WriteHeader(http.StatusCreated)
	w.Write(utils.JSONResponse(http.StatusCreated, true, "Creado exitosamente", sr))
}

// GetByID godoc
// @Summary     Obtener estado por ID
// @Tags        StatusRequest
// @Produce     json
// @Param       id   path      int  true  "ID del estado"
// @Success     200  {object}  utils.SuccessResponse
// @Failure     400  {object}  utils.ErrorResponse
// @Failure     404  {object}  utils.ErrorResponse
// @Router      /masters/status-requests/{id} [get]
func (h *StatusRequestHandler) GetByID(w http.ResponseWriter, r *http.Request) {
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
		logrus.WithField("func", "GetByID").Error(err)
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Estado no encontrado", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})), http.StatusNotFound)
		return
	}

	logrus.WithField("func", "GetByID").Info("Estado encontrado")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Encontrado", result))
}

// Update godoc
// @Summary     Actualizar estado por ID
// @Tags        StatusRequest
// @Accept      json
// @Produce     json
// @Param       id    path      int                  true  "ID del estado"
// @Param       data  body      models.StatusRequest true  "Datos a actualizar"
// @Success     200   {object}  utils.SuccessResponse
// @Failure     400   {object}  utils.ErrorResponse
// @Failure     500   {object}  utils.ErrorResponse
// @Router      /masters/status-requests/{id} [put]
func (h *StatusRequestHandler) Update(w http.ResponseWriter, r *http.Request) {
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

	var sr models.StatusRequest
	if err := json.NewDecoder(r.Body).Decode(&sr); err != nil {
		logrus.WithField("func", "Update").Error(err)
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "JSON inválido", []utils.ErrorDetail{
			{Field: "body", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	sr.ID = uint(id)
	if err := h.Service.UpdateByID(&sr); err != nil {
		logrus.WithField("func", "Update").Error(err)
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error actualizando", []utils.ErrorDetail{
			{Field: "update", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}

	logrus.WithField("func", "Update").Info("Estado actualizado correctamente")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Actualizado correctamente", sr))
}

// Delete godoc
// @Summary     Eliminar estado por ID
// @Tags        StatusRequest
// @Produce     json
// @Param       id  path      int  true  "ID del estado"
// @Success     200  {object}  utils.SuccessResponse
// @Failure     400  {object}  utils.ErrorResponse
// @Failure     404  {object}  utils.ErrorResponse
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /masters/status-requests/{id} [delete]
func (h *StatusRequestHandler) Delete(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "id")

	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		logrus.WithField("func", "Delete").Error(err)
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	// Verificar existencia antes de eliminar
	_, err = h.Service.GetByID(uint(id))
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "Delete", "id": id, "error": err}).Warn("Estado no encontrado")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Estado no encontrado", []utils.ErrorDetail{
			{Field: "id", Message: "No se encontró un estado con ese ID"},
		})), http.StatusNotFound)
		return
	}

	if err := h.Service.DeleteByID(uint(id)); err != nil {
		logrus.WithField("func", "Delete").Error(err)
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error eliminando", []utils.ErrorDetail{
			{Field: "delete", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}

	logrus.WithFields(logrus.Fields{"func": "Delete", "id": id}).Info("Estado eliminado correctamente")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Estado eliminado correctamente", map[string]uint{"id": uint(id)}))
}

// List godoc
// @Summary     Listar todos los estados
// @Tags        StatusRequest
// @Produce     json
// @Success     200  {object}  utils.SuccessResponse
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /masters/status-requests [get]
func (h *StatusRequestHandler) List(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	result, err := h.Service.List()
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "List", "error": err}).Error("Error listando estados")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error listando", []utils.ErrorDetail{
			{Field: "list", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}
	logrus.WithFields(logrus.Fields{"func": "List", "cantidad": len(result)}).Info("Listado exitoso")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Listado exitoso", result))
}

// GetByOrder godoc
// @Summary     Obtener estado por número de orden
// @Tags        StatusRequest
// @Produce     json
// @Param       orden  path      int  true  "Número de orden"
// @Success     200    {object}  utils.SuccessResponse
// @Failure     400    {object}  utils.ErrorResponse
// @Failure     500    {object}  utils.ErrorResponse
// @Router      /masters/status-requests/orden/{orden} [get]
func (h *StatusRequestHandler) GetByOrder(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	ordenParam := chi.URLParam(r, "orden")

	result, err := h.Service.GetByOrder(ordenParam)
	if err != nil {
		logrus.WithField("func", "GetByOrder").Error(err)
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error obteniendo estado", []utils.ErrorDetail{
			{Field: "getByOrder", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}

	logrus.WithField("func", "GetByOrder").Info("Estado obtenido correctamente")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Estado encontrado", result))
}
