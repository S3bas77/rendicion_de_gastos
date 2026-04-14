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

// Alias de tipo para ExpenseRendition
type modelExpenseRendition = models.ExpenseRendition

// ExpenseRenditionHandler gestiona las peticiones HTTP para rendiciones de gastos.
type ExpenseRenditionHandler struct {
	Service *usecase.ExpenseRenditionService
	Config  *config.Config
}

// NewExpenseRenditionHandler crea una nueva instancia de ExpenseRenditionHandler.
func NewExpenseRenditionHandler(service *usecase.ExpenseRenditionService, cfg *config.Config) *ExpenseRenditionHandler {
	return &ExpenseRenditionHandler{Service: service, Config: cfg}
}

// Create godoc
// @Summary     Crear rendición de gastos
// @Tags        RendicionesGastos
// @Accept      json
// @Produce     json
// @Param       rendicion  body      modelExpenseRendition  true  "Datos de entrada"
// @Success     201        {object}  utils.SuccessResponse
// @Failure     400        {object}  utils.ErrorResponse
// @Failure     500        {object}  utils.ErrorResponse
// @Router      /gastos/rendicion [post]
func (h *ExpenseRenditionHandler) Create(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var req modelExpenseRendition
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "Request inválido", nil)), http.StatusBadRequest)
		return
	}

	if err := h.Service.Create(&req); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Create", "error": err}).Error("Error Rendición ")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error Rendición", []utils.ErrorDetail{
			{Field: "create", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write(utils.JSONResponse(http.StatusCreated, true, "Rendición creada correctamente", req))
}

// GetByID godoc
// @Summary     Obtener rendición por ID
// @Tags        RendicionesGastos
// @Produce     json
// @Param       id   path      int  true  "ID de la rendición"
// @Success     200  {object}  utils.SuccessResponse
// @Failure     400  {object}  utils.ErrorResponse
// @Failure     404  {object}  utils.ErrorResponse
// @Router      /gastos/rendicion/{id} [get]
func (h *ExpenseRenditionHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", []utils.ErrorDetail{{Field: "id", Message: err.Error()}})), http.StatusBadRequest)
		return
	}
	resultado, err := h.Service.GetByID(uint(id))
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "GetByID", "error": err}).Warn("Rendición no encontrada")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Rendición no encontrada", nil)), http.StatusNotFound)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Operación exitosa", resultado))
}

// GetByIDSolicitud godoc
// @Summary     Obtener rendición por ID Solicitud
// @Tags        RendicionesGastos
// @Produce     json
// @Param       id   path      string  true  "ID de la Solicitud"
// @Success     200  {object}  utils.SuccessResponse
// @Failure     400  {object}  utils.ErrorResponse
// @Failure     404  {object}  utils.ErrorResponse
// @Router      /gastos/rendicion/solicitud/{id} [get]
func (h *ExpenseRenditionHandler) GetByIDSolicitud(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "id")
	//id, err := strconv.ParseUint(idParam, 10, 32)
	//if err != nil {
	//	http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", []utils.ErrorDetail{{Field: "id", Message: err.Error()}})), http.StatusBadRequest)
	//	return
	//}
	resultado, err := h.Service.GetByIDSolicitud(idParam)
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "GetByID", "error": err}).Warn("Rendición no encontrada")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Rendición no encontrada", nil)), http.StatusNotFound)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Operación exitosa", resultado))
}

// List godoc
// @Summary     Listar rendiciones de gastos
// @Tags        RendicionesGastos
// @Produce     json
// @Success     200  {object}  utils.SuccessResponse
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /gastos/rendiciones [get]
func (h *ExpenseRenditionHandler) List(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	list, err := h.Service.GetAll()
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "List", "error": err}).Error("Error obteniendo rendiciones")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error obteniendo rendiciones", []utils.ErrorDetail{{Field: "internal", Message: err.Error()}})), http.StatusInternalServerError)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Rendiciones obtenidas correctamente", list))
}

// Update godoc
// @Summary     Actualizar rendición de gastos
// @Tags        RendicionesGastos
// @Accept      json
// @Produce     json
// @Param       id         path      int                     true  "ID de la rendición"
// @Param       rendicion  body      modelExpenseRendition   true  "Datos actualizados"
// @Success     200        {object}  utils.SuccessResponse
// @Failure     400        {object}  utils.ErrorResponse
// @Failure     500        {object}  utils.ErrorResponse
// @Router      /gastos/rendicion/{id} [put]
func (h *ExpenseRenditionHandler) Update(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", nil)), http.StatusBadRequest)
		return
	}
	var req modelExpenseRendition
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "JSON inválido", nil)), http.StatusBadRequest)
		return
	}
	req.ID = int(id)
	if err := h.Service.Update(&req); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Update", "error": err}).Error("Error actualizando rendición")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error actualizando rendición", nil)), http.StatusInternalServerError)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Rendición actualizada correctamente", req))
}

// Delete godoc
// @Summary     Eliminar rendición de gastos
// @Tags        RendicionesGastos
// @Produce     json
// @Param       id  path      int  true  "ID de la rendición"
// @Success     200 {object}  utils.SuccessResponse
// @Failure     400 {object}  utils.ErrorResponse
// @Failure     404 {object}  utils.ErrorResponse
// @Router      /gastos/rendicion/{id} [delete]
func (h *ExpenseRenditionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", nil)), http.StatusBadRequest)
		return
	}
	// Validar existencia
	if exists, err := h.Service.Exists(uint(id)); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error interno", nil)), http.StatusInternalServerError)
		return
	} else if !exists {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Rendición no encontrada", nil)), http.StatusNotFound)
		return
	}
	if err := h.Service.Delete(uint(id)); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Delete", "error": err}).Error("Error eliminando rendición")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error eliminando rendición", nil)), http.StatusInternalServerError)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Rendición eliminada correctamente", map[string]uint{"id": uint(id)}))
}
