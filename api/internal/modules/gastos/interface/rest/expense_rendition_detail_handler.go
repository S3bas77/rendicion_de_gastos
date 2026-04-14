package rest

import (
	"encoding/json"
	"net/http"
	"strconv"

	"GoTest/internal/config"
	"GoTest/internal/modules/gastos/application/usecase"
	"GoTest/internal/modules/gastos/domain/models"
	"GoTest/internal/utils"

	"github.com/go-chi/chi/v5"
	"github.com/sirupsen/logrus"
)

type modelExpenseRenditionDetail = models.ExpenseRenditionDetail

// ExpenseRenditionDetailHandler gestiona las peticiones HTTP para los detalles de rendición.
type ExpenseRenditionDetailHandler struct {
	Service *usecase.ExpenseRenditionDetailService
	Config  *config.Config
}

// NewExpenseRenditionDetailHandler crea una nueva instancia de ExpenseRenditionDetailHandler.
func NewExpenseRenditionDetailHandler(s *usecase.ExpenseRenditionDetailService, cfg *config.Config) *ExpenseRenditionDetailHandler {
	return &ExpenseRenditionDetailHandler{Service: s, Config: cfg}
}

// CreateDetail crea un nuevo detalle de rendición.
// @Summary     Crear detalle de rendición
// @Tags        RendicionesGastosDetalle
// @Accept      json
// @Produce     json
// @Param       detalle  body      modelExpenseRenditionDetail  true  "Datos de entrada"
// @Success     201      {object}  utils.SuccessResponse
// @Failure     400      {object}  utils.ErrorResponse
// @Failure     500      {object}  utils.ErrorResponse
// @Router      /gastos/rendicion/detalle [post]
func (h *ExpenseRenditionDetailHandler) Create(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var req modelExpenseRenditionDetail
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "Request inválido", nil)), http.StatusBadRequest)
		return
	}
	if err := h.Service.Create(&req); err != nil {
		logrus.WithFields(logrus.Fields{"func": "CreateDetail", "error": err}).Error("Error creando detalle")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error creando detalle", nil)), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
	w.Write(utils.JSONResponse(http.StatusCreated, true, "Detalle creado correctamente", req))
}

// GetDetailByID obtiene un detalle por su ID.
// @Summary     Obtener detalle por ID
// @Tags        RendicionesGastosDetalle
// @Produce     json
// @Param       id   path      int  true  "ID del detalle"
// @Success     200  {object}  utils.SuccessResponse
// @Failure     400  {object}  utils.ErrorResponse
// @Failure     404  {object}  utils.ErrorResponse
// @Router      /gastos/rendicion/detalle/{id} [get]
func (h *ExpenseRenditionDetailHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", nil)), http.StatusBadRequest)
		return
	}
	obj, err := h.Service.GetByID(uint(id))
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "GetByIDDetail", "error": err}).Warn("Detalle no encontrado")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Detalle no encontrado", nil)), http.StatusNotFound)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Operación exitosa", obj))
}

// ListDetails lista todos los detalles.
// @Summary     Listar detalles de rendición
// @Tags        RendicionesGastosDetalle
// @Produce     json
// @Success     200  {object}  utils.SuccessResponse
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /gastos/rendicion/detalles [get]
func (h *ExpenseRenditionDetailHandler) List(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	list, err := h.Service.GetAll()
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "ListDetails", "error": err}).Error("Error obteniendo detalles")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error obteniendo detalles", nil)), http.StatusInternalServerError)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Detalles obtenidos correctamente", list))
}

// UpdateDetail actualiza un detalle existente.
// @Summary     Actualizar detalle de rendición
// @Tags        RendicionesGastosDetalle
// @Accept      json
// @Produce     json
// @Param       id       path      int                             true  "ID del detalle"
// @Param       detalle  body      modelExpenseRenditionDetail    true  "Datos actualizados"
// @Success     200      {object}  utils.SuccessResponse
// @Failure     400      {object}  utils.ErrorResponse
// @Failure     500      {object}  utils.ErrorResponse
// @Router      /gastos/rendicion/detalle/{id} [put]
func (h *ExpenseRenditionDetailHandler) Update(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", nil)), http.StatusBadRequest)
		return
	}
	var req modelExpenseRenditionDetail
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "JSON inválido", nil)), http.StatusBadRequest)
		return
	}
	req.ID = int(id)
	if err := h.Service.Update(&req); err != nil {
		logrus.WithFields(logrus.Fields{"func": "UpdateDetail", "error": err}).Error("Error actualizando detalle")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error actualizando detalle", nil)), http.StatusInternalServerError)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Detalle actualizado correctamente", req))
}

// DeleteDetail elimina un detalle.
// @Summary     Eliminar detalle de rendición
// @Tags        RendicionesGastosDetalle
// @Produce     json
// @Param       id  path      int  true  "ID del detalle"
// @Success     200 {object}  utils.SuccessResponse
// @Failure     400 {object}  utils.ErrorResponse
// @Failure     404 {object}  utils.ErrorResponse
// @Router      /gastos/rendicion/detalle/{id} [delete]
func (h *ExpenseRenditionDetailHandler) Delete(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", nil)), http.StatusBadRequest)
		return
	}
	if exists, err := h.Service.Exists(uint(id)); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error interno", nil)), http.StatusInternalServerError)
		return
	} else if !exists {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Detalle no encontrado", nil)), http.StatusNotFound)
		return
	}
	if err := h.Service.Delete(uint(id)); err != nil {
		logrus.WithFields(logrus.Fields{"func": "DeleteDetail", "error": err}).Error("Error eliminando detalle")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error eliminando detalle", nil)), http.StatusInternalServerError)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Detalle eliminado correctamente", map[string]uint{"id": uint(id)}))
}
