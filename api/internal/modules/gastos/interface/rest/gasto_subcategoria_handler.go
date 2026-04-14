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

type modelGastoSubcategoria = models.GastoSubcategoria

type GastoSubcategoriaHandler struct {
	Service *usecase.GastoSubcategoriaService
	Config  *config.Config
}

func NewGastoSubcategoriaHandler(service *usecase.GastoSubcategoriaService, cfg *config.Config) *GastoSubcategoriaHandler {
	return &GastoSubcategoriaHandler{Service: service, Config: cfg}
}

// Create godoc
// @Summary     Crear Gasto Subcategoría
// @Tags        GastoSubcategoria
// @Accept      json
// @Produce     json
// @Param       body  body      modelGastoSubcategoria  true  "Datos de la subcategoría"
// @Success     201   {object}  utils.SuccessResponse
// @Failure     400   {object}  utils.ErrorResponse
// @Failure     500   {object}  utils.ErrorResponse
// @Router      /gastos/gastoSubcategoria [post]
func (h *GastoSubcategoriaHandler) Create(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var obj modelGastoSubcategoria
	if err := json.NewDecoder(r.Body).Decode(&obj); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(
			http.StatusBadRequest, "JSON inválido",
			[]utils.ErrorDetail{{Field: "body", Message: err.Error()}})),
			http.StatusBadRequest)
		return
	}

	if err := h.Service.Create(&obj); err != nil {
		logrus.WithFields(logrus.Fields{
			"module": "gastos.gasto_subcategoria",
			"func":   "Create",
			"error":  err,
		}).Error("Error creando subcategoría")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error creando subcategoría", nil)), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write(utils.JSONResponse(http.StatusCreated, true, "Subcategoría creada exitosamente", obj))
}

// Listar godoc
// @Summary     Listar Gasto Subcategorías
// @Tags        GastoSubcategoria
// @Produce     json
// @Success     200  {object}  utils.SuccessResponse
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /gastos/gastoSubcategorias [get]
func (h *GastoSubcategoriaHandler) Listar(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	list, err := h.Service.GetAll()
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module": "gastos.gasto_subcategoria",
			"func":   "Listar",
			"error":  err,
		}).Error("Error listando subcategorías")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error obteniendo subcategorías", nil)), http.StatusInternalServerError)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Listado exitoso", list))
}

// GetByID godoc
// @Summary     Obtener Subcategoría por ID
// @Tags        GastoSubcategoria
// @Produce     json
// @Param       id  path      int  true  "ID de la subcategoría"
// @Success     200 {object}  utils.SuccessResponse
// @Failure     400 {object}  utils.ErrorResponse
// @Failure     404 {object}  utils.ErrorResponse
// @Router      /gastos/gastoSubcategoria/{id} [get]
func (h *GastoSubcategoriaHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", nil)), http.StatusBadRequest)
		return
	}

	obj, err := h.Service.GetByID(uint(id))
	if err != nil || obj == nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Subcategoría no encontrada", nil)), http.StatusNotFound)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Subcategoría encontrada", obj))
}

// Update godoc
// @Summary     Actualizar Subcategoría
// @Tags        GastoSubcategoria
// @Accept      json
// @Produce     json
// @Param       id    path      int                     true  "ID"
// @Param       body  body      modelGastoSubcategoria  true  "Datos actualizados"
// @Success     200   {object}  utils.SuccessResponse
// @Failure     400   {object}  utils.ErrorResponse
// @Failure     404   {object}  utils.ErrorResponse
// @Failure     500   {object}  utils.ErrorResponse
// @Router      /gastos/gastoSubcategoria/{id} [put]
func (h *GastoSubcategoriaHandler) Update(w http.ResponseWriter, r *http.Request) {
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

	var obj modelGastoSubcategoria
	if err := json.NewDecoder(r.Body).Decode(&obj); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "JSON inválido", nil)), http.StatusBadRequest)
		return
	}
	obj.ID = int(id)

	if err := h.Service.Update(&obj); err != nil {
		logrus.WithFields(logrus.Fields{
			"module": "gastos.gasto_subcategoria",
			"func":   "Update",
			"error":  err,
		}).Error("Error actualizando subcategoría")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error actualizando subcategoría", nil)), http.StatusInternalServerError)
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "Subcategoría actualizada correctamente", obj))
}

// Delete godoc
// @Summary     Eliminar Subcategoría
// @Tags        GastoSubcategoria
// @Produce     json
// @Param       id  path      int  true  "ID"
// @Success     200 {object}  utils.SuccessResponse
// @Failure     400 {object}  utils.ErrorResponse
// @Failure     404 {object}  utils.ErrorResponse
// @Failure     500 {object}  utils.ErrorResponse
// @Router      /gastos/gastoSubcategoria/{id} [delete]
func (h *GastoSubcategoriaHandler) Delete(w http.ResponseWriter, r *http.Request) {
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
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error eliminando subcategoría", nil)), http.StatusInternalServerError)
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "Subcategoría eliminada correctamente", map[string]uint{"id": uint(id)}))
}

// ----- Extras definidos en el Service/Port -----

// FindByCategoriaID godoc
// @Summary     Listar subcategorías por ID de categoría
// @Tags        GastoSubcategoria
// @Produce     json
// @Param       categoriaID  path      int  true  "ID de categoría"
// @Success     200          {object}  utils.SuccessResponse
// @Failure     400          {object}  utils.ErrorResponse
// @Router      /gastos/gastoSubcategorias/categoria/{categoriaID} [get]
func (h *GastoSubcategoriaHandler) FindByCategoriaID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "categoriaID")
	catID, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "categoriaID inválido", nil)), http.StatusBadRequest)
		return
	}

	list, err := h.Service.FindByCategoriaID(uint(catID))
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error obteniendo subcategorías", nil)), http.StatusInternalServerError)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Listado exitoso", list))
}

// FindByCuentaContableID godoc
// @Summary     Listar subcategorías por ID de cuenta contable
// @Tags        GastoSubcategoria
// @Produce     json
// @Param       cuentaID  path      int  true  "ID de cuenta contable"
// @Success     200       {object}  utils.SuccessResponse
// @Failure     400       {object}  utils.ErrorResponse
// @Router      /gastos/gastoSubcategorias/cuenta/{cuentaID} [get]
func (h *GastoSubcategoriaHandler) FindByCuentaContableID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "cuentaID")
	cuentaID, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "cuentaID inválido", nil)), http.StatusBadRequest)
		return
	}

	list, err := h.Service.FindByCuentaContableID(uint(cuentaID))
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error obteniendo subcategorías", nil)), http.StatusInternalServerError)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Listado exitoso", list))
}

// GetByNameInCategoria godoc
// @Summary     Obtener subcategoría por nombre dentro de una categoría
// @Tags        GastoSubcategoria
// @Produce     json
// @Param       categoriaID  path      int     true  "ID de categoría"
// @Param       name         path      string  true  "Nombre de la subcategoría"
// @Success     200          {object}  utils.SuccessResponse
// @Failure     404          {object}  utils.ErrorResponse
// @Router      /gastos/gastoSubcategoria/categoria/{categoriaID}/name/{name} [get]
func (h *GastoSubcategoriaHandler) GetByNameInCategoria(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	cidParam := chi.URLParam(r, "categoriaID")
	cid, err := strconv.ParseUint(cidParam, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "categoriaID inválido", nil)), http.StatusBadRequest)
		return
	}
	name := chi.URLParam(r, "name")

	obj, err := h.Service.GetByNameInCategoria(uint(cid), name)
	if err != nil || obj == nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Subcategoría no encontrada", nil)), http.StatusNotFound)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Subcategoría encontrada", obj))
}

// ExistsByNameInCategoria godoc
// @Summary     Verificar existencia de subcategoría por nombre dentro de una categoría
// @Tags        GastoSubcategoria
// @Produce     json
// @Param       categoriaID  path      int     true  "ID de categoría"
// @Param       name         path      string  true  "Nombre de la subcategoría"
// @Success     200          {object}  utils.SuccessResponse
// @Router      /gastos/gastoSubcategoria/categoria/{categoriaID}/exists/{name} [get]
func (h *GastoSubcategoriaHandler) ExistsByNameInCategoria(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	cidParam := chi.URLParam(r, "categoriaID")
	cid, err := strconv.ParseUint(cidParam, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "categoriaID inválido", nil)), http.StatusBadRequest)
		return
	}
	name := chi.URLParam(r, "name")

	ok, err := h.Service.ExistsByNameInCategoria(uint(cid), name)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error verificando subcategoría", nil)), http.StatusInternalServerError)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Consulta de existencia exitosa", map[string]bool{"exists": ok}))
}

// GetActiveByCategoriaID godoc
// @Summary     Listar subcategorías activas por categoría
// @Tags        GastoSubcategoria
// @Produce     json
// @Param       categoriaID  path      int  true  "ID de categoría"
// @Success     200          {object}  utils.SuccessResponse
// @Failure     400          {object}  utils.ErrorResponse
// @Router      /gastos/gastoSubcategorias/categoria/{categoriaID}/activos [get]
func (h *GastoSubcategoriaHandler) GetActiveByCategoriaID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	cidParam := chi.URLParam(r, "categoriaID")
	cid, err := strconv.ParseUint(cidParam, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "categoriaID inválido", nil)), http.StatusBadRequest)
		return
	}

	list, err := h.Service.GetActiveByCategoriaID(uint(cid))
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error obteniendo subcategorías", nil)), http.StatusInternalServerError)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Listado exitoso", list))
}

// GetByIDWithJoins godoc
// @Summary     Obtener subcategoría por ID con joins (categoría y cuenta)
// @Tags        GastoSubcategoria
// @Produce     json
// @Param       id  path      int  true  "ID de la subcategoría"
// @Success     200 {object}  utils.SuccessResponse
// @Failure     400 {object}  utils.ErrorResponse
// @Failure     404 {object}  utils.ErrorResponse
// @Router      /gastos/gastoSubcategoria/{id}/with-joins [get]
func (h *GastoSubcategoriaHandler) GetByIDWithJoins(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", nil)), http.StatusBadRequest)
		return
	}

	obj, err := h.Service.GetByIDWithJoins(uint(id))
	if err != nil || obj == nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Subcategoría no encontrada", nil)), http.StatusNotFound)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Subcategoría encontrada", obj))
}
