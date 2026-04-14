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

type modelProveedor = models.Proveedor

type ProveedorHandler struct {
	Service *usecase.ProveedorService
	Config  *config.Config
}

func NewProveedorHandler(service *usecase.ProveedorService, cfg *config.Config) *ProveedorHandler {
	return &ProveedorHandler{Service: service, Config: cfg}
}

// Create godoc
// @Summary     Crear Proveedor
// @Tags        Proveedor
// @Accept      json
// @Produce     json
// @Param       body  body      modelProveedor  true  "Datos del proveedor"
// @Success     201   {object}  utils.SuccessResponse
// @Failure     400   {object}  utils.ErrorResponse
// @Failure     500   {object}  utils.ErrorResponse
// @Router      /gastos/proveedores [post]
func (h *ProveedorHandler) Create(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var obj modelProveedor
	if err := json.NewDecoder(r.Body).Decode(&obj); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(
			http.StatusBadRequest, "JSON inválido", []utils.ErrorDetail{{Field: "body", Message: err.Error()}},
		)), http.StatusBadRequest)
		return
	}

	if err := h.Service.Create(&obj); err != nil {
		logrus.WithFields(logrus.Fields{"module": "gastos.proveedor", "func": "Create", "error": err}).Error("Error creando proveedor")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error creando proveedor", nil)), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write(utils.JSONResponse(http.StatusCreated, true, "Proveedor creado", obj))
}

// Listar godoc
// @Summary     Listar Proveedores
// @Tags        Proveedor
// @Produce     json
// @Success     200  {object}  utils.SuccessResponse
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /gastos/proveedores [get]
func (h *ProveedorHandler) Listar(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	list, err := h.Service.GetAll()
	if err != nil {
		logrus.WithFields(logrus.Fields{"module": "gastos.proveedor", "func": "Listar", "error": err}).Error("Error listando proveedores")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error obteniendo proveedores", nil)), http.StatusInternalServerError)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Listado exitoso", list))
}

// GetByID godoc
// @Summary     Obtener Proveedor por ID
// @Tags        Proveedor
// @Produce     json
// @Param       id  path      int  true  "ID"
// @Success     200 {object}  utils.SuccessResponse
// @Failure     400 {object}  utils.ErrorResponse
// @Failure     404 {object}  utils.ErrorResponse
// @Router      /gastos/proveedores/{id} [get]
func (h *ProveedorHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	idParam := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", nil)), http.StatusBadRequest)
		return
	}

	obj, err := h.Service.GetByID(uint(id))
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Proveedor no encontrado", nil)), http.StatusNotFound)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Proveedor encontrado", obj))
}

// Update godoc
// @Summary     Actualizar Proveedor
// @Tags        Proveedor
// @Accept      json
// @Produce     json
// @Param       id    path      int             true  "ID"
// @Param       body  body      modelProveedor  true  "Datos actualizados"
// @Success     200   {object}  utils.SuccessResponse
// @Failure     400   {object}  utils.ErrorResponse
// @Failure     404   {object}  utils.ErrorResponse
// @Failure     500   {object}  utils.ErrorResponse
// @Router      /gastos/proveedores/{id} [put]
func (h *ProveedorHandler) Update(w http.ResponseWriter, r *http.Request) {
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

	var obj modelProveedor
	if err := json.NewDecoder(r.Body).Decode(&obj); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "JSON inválido", nil)), http.StatusBadRequest)
		return
	}
	obj.ID = int(id)

	if err := h.Service.Update(&obj); err != nil {
		logrus.WithFields(logrus.Fields{"module": "gastos.proveedor", "func": "Update", "error": err}).Error("Error actualizando proveedor")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error actualizando proveedor", nil)), http.StatusInternalServerError)
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "Proveedor actualizado", obj))
}

// Delete godoc
// @Summary     Eliminar Proveedor
// @Tags        Proveedor
// @Produce     json
// @Param       id  path      int  true  "ID"
// @Success     200 {object}  utils.SuccessResponse
// @Failure     400 {object}  utils.ErrorResponse
// @Failure     404 {object}  utils.ErrorResponse
// @Failure     500 {object}  utils.ErrorResponse
// @Router      /gastos/proveedores/{id} [delete]
func (h *ProveedorHandler) Delete(w http.ResponseWriter, r *http.Request) {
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
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error eliminando proveedor", nil)), http.StatusInternalServerError)
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "Proveedor eliminado", map[string]uint{"id": uint(id)}))
}

// GetByNIT godoc
// @Summary     Obtener Proveedor por NIT
// @Tags        Proveedor
// @Produce     json
// @Param       nit  path      string  true  "NIT"
// @Success     200 {object}  utils.SuccessResponse
// @Failure     404 {object}  utils.ErrorResponse
// @Router      /gastos/proveedores/nit/{nit} [get]
func (h *ProveedorHandler) GetByNIT(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	nit := chi.URLParam(r, "nit")
	obj, err := h.Service.GetByNIT(nit)
	if err != nil || obj == nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Proveedor no encontrado", nil)), http.StatusNotFound)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Proveedor encontrado", obj))
}

// ExistsByNIT godoc
// @Summary     Verificar existencia por NIT
// @Tags        Proveedor
// @Produce     json
// @Param       nit  path      string  true  "NIT"
// @Success     200 {object}  utils.SuccessResponse
// @Router      /gastos/proveedores/exists/{nit} [get]
func (h *ProveedorHandler) ExistsByNIT(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	nit := chi.URLParam(r, "nit")
	ok, err := h.Service.ExistsByNIT(nit)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error verificando NIT", nil)), http.StatusInternalServerError)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Consulta de existencia exitosa", map[string]bool{"exists": ok}))
}

// FindByNombre godoc
// @Summary     Buscar Proveedores por nombre (case-insensitive, contiene)
// @Tags        Proveedor
// @Produce     json
// @Param       q  query     string  true  "Texto a buscar en nombre (se usa %q%)"
// @Success     200 {object} utils.SuccessResponse
// @Failure     400 {object} utils.ErrorResponse
// @Router      /gastos/proveedores/search [get]
func (h *ProveedorHandler) FindByNombre(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	q := r.URL.Query().Get("q")
	if q == "" {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "Parámetro 'q' es requerido", nil)), http.StatusBadRequest)
		return
	}

	list, err := h.Service.FindByNombre(q)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error buscando proveedores", nil)), http.StatusInternalServerError)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Búsqueda exitosa", list))
}
