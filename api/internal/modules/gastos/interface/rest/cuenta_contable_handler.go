package rest

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/gastos/application/usecase"
	"GoTest/internal/modules/gastos/domain/models"
	"GoTest/internal/utils"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/sirupsen/logrus"
)

type modelCuentaContable = models.CuentaContable

type CuentaContableHandler struct {
	Service *usecase.CuentaContableService
	Config  *config.Config
}

func NewCuentaContableHandler(service *usecase.CuentaContableService, cfg *config.Config) *CuentaContableHandler {
	return &CuentaContableHandler{Service: service, Config: cfg}
}

// Create godoc
// @Summary     Crear Cuenta Contable
// @Tags        CuentaContable
// @Accept      json
// @Produce     json
// @Param       cuenta  body      modelCuentaContable  true  "Datos de la cuenta contable"
// @Success     201     {object}  utils.SuccessResponse
// @Failure     400     {object}  utils.ErrorResponse
// @Failure     500     {object}  utils.ErrorResponse
// @Router      /gastos/cuentaContable [post]
func (h *CuentaContableHandler) Create(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var obj modelCuentaContable
	if err := json.NewDecoder(r.Body).Decode(&obj); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(
			http.StatusBadRequest,
			"JSON inválido",
			[]utils.ErrorDetail{{Field: "body", Message: err.Error()}},
		)), http.StatusBadRequest)
		return
	}

	if err := h.Service.Create(&obj); err != nil {
		logrus.WithFields(logrus.Fields{
			"module": "gastos.cuenta_contable",
			"func":   "Create",
			"error":  err,
		}).Error("Error creando cuenta contable")

		http.Error(w, string(utils.JSONErrorResponse(
			http.StatusInternalServerError,
			"Error creando cuenta contable",
			[]utils.ErrorDetail{{Field: "create", Message: err.Error()}},
		)), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write(utils.JSONResponse(http.StatusCreated, true, "Cuenta contable creada exitosamente", obj))
}

// Listar godoc
// @Summary     Listar Cuentas Contables
// @Tags        CuentaContable
// @Produce     json
// @Success     200  {object}  utils.SuccessResponse
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /gastos/cuentaContables [get]
func (h *CuentaContableHandler) Listar(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	list, err := h.Service.GetAll()
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module": "gastos.cuenta_contable",
			"func":   "Listar",
			"error":  err,
		}).Error("Error listando cuentas contables")

		http.Error(w, string(utils.JSONErrorResponse(
			http.StatusInternalServerError,
			"Error obteniendo cuentas contables",
			nil,
		)), http.StatusInternalServerError)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Listado exitoso", list))
}

// GetByID godoc
// @Summary     Obtener Cuenta Contable por ID
// @Tags        CuentaContable
// @Produce     json
// @Param       id  path      int  true  "ID de la cuenta"
// @Success     200 {object}  utils.SuccessResponse
// @Failure     400 {object}  utils.ErrorResponse
// @Failure     404 {object}  utils.ErrorResponse
// @Router      /gastos/cuentaContable/{id} [get]
func (h *CuentaContableHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	idParam := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", nil)), http.StatusBadRequest)
		return
	}

	obj, err := h.Service.GetByID(uint(id))
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Cuenta contable no encontrada", nil)), http.StatusNotFound)
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "Cuenta contable encontrada", obj))
}

// Update godoc
// @Summary     Actualizar Cuenta Contable
// @Tags        CuentaContable
// @Accept      json
// @Produce     json
// @Param       id      path      int                   true  "ID de la cuenta"
// @Param       cuenta  body      modelCuentaContable   true  "Datos actualizados"
// @Success     200     {object}  utils.SuccessResponse
// @Failure     400     {object}  utils.ErrorResponse
// @Failure     404     {object}  utils.ErrorResponse
// @Failure     500     {object}  utils.ErrorResponse
// @Router      /gastos/cuentaContable/{id} [put]
func (h *CuentaContableHandler) Update(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	idParam := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", nil)), http.StatusBadRequest)
		return
	}

	exists, _ := h.Service.Exists(uint(id))
	if !exists {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Registro no encontrado", nil)), http.StatusNotFound)
		return
	}

	var obj modelCuentaContable
	if err := json.NewDecoder(r.Body).Decode(&obj); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "JSON inválido", nil)), http.StatusBadRequest)
		return
	}
	obj.ID = int(id)

	if err := h.Service.Update(&obj); err != nil {
		logrus.WithFields(logrus.Fields{
			"module": "gastos.cuenta_contable",
			"func":   "Update",
			"error":  err,
		}).Error("Error actualizando cuenta contable")

		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error actualizando cuenta contable", nil)), http.StatusInternalServerError)
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "Cuenta contable actualizada correctamente", obj))
}

// Delete godoc
// @Summary     Eliminar Cuenta Contable
// @Tags        CuentaContable
// @Produce     json
// @Param       id  path      int  true  "ID de la cuenta"
// @Success     200 {object}  utils.SuccessResponse
// @Failure     400 {object}  utils.ErrorResponse
// @Failure     404 {object}  utils.ErrorResponse
// @Failure     500 {object}  utils.ErrorResponse
// @Router      /gastos/cuentaContable/{id} [delete]
func (h *CuentaContableHandler) Delete(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	idParam := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", nil)), http.StatusBadRequest)
		return
	}

	exists, _ := h.Service.Exists(uint(id))
	if !exists {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Registro no encontrado", nil)), http.StatusNotFound)
		return
	}

	if err := h.Service.Delete(uint(id)); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error eliminando cuenta contable", nil)), http.StatusInternalServerError)
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "Cuenta contable eliminada correctamente", map[string]uint{"id": uint(id)}))
}

// GetByCode godoc
// @Summary     Obtener Cuenta Contable por Código
// @Tags        CuentaContable
// @Produce     json
// @Param       code  path      string  true  "Código de cuenta (account_code)"
// @Success     200   {object}  utils.SuccessResponse
// @Failure     404   {object}  utils.ErrorResponse
// @Router      /gastos/cuentaContable/code/{code} [get]
func (h *CuentaContableHandler) GetByCode(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	code := chi.URLParam(r, "code")
	obj, err := h.Service.GetByCode(code)
	if err != nil || obj == nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Cuenta contable no encontrada", nil)), http.StatusNotFound)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Cuenta contable encontrada", obj))
}

// ExistsByCode godoc
// @Summary     Verificar existencia por Código
// @Tags        CuentaContable
// @Produce     json
// @Param       code  path      string  true  "Código de cuenta (account_code)"
// @Success     200   {object}  utils.SuccessResponse
// @Router      /gastos/cuentaContable/exists/{code} [get]
func (h *CuentaContableHandler) ExistsByCode(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	code := chi.URLParam(r, "code")
	ok, err := h.Service.ExistsByCode(code)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error verificando código", nil)), http.StatusInternalServerError)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Consulta de existencia exitosa", map[string]bool{"exists": ok}))
}
