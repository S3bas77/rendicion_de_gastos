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

type modelGastoCategoria = models.GastoCategoria

type GastoCategoriaHandler struct {
	Service *usecase.GastoCategoriaService
	Config  *config.Config
}

func NewGastoCategoriaHandler(service *usecase.GastoCategoriaService, cfg *config.Config) *GastoCategoriaHandler {
	return &GastoCategoriaHandler{Service: service, Config: cfg}
}

// Create godoc
// @Summary     Crear Gasto Categoría
// @Tags        GastoCategoria
// @Accept      json
// @Produce     json
// @Param       body  body      modelGastoCategoria  true  "Datos de la categoría"
// @Success     201   {object}  utils.SuccessResponse
// @Failure     400   {object}  utils.ErrorResponse
// @Failure     500   {object}  utils.ErrorResponse
// @Router      /gastos/gastoCategoria [post]
func (h *GastoCategoriaHandler) Create(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var obj modelGastoCategoria
	if err := json.NewDecoder(r.Body).Decode(&obj); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "JSON inválido",
			[]utils.ErrorDetail{{Field: "body", Message: err.Error()}})), http.StatusBadRequest)
		return
	}

	if err := h.Service.Create(&obj); err != nil {
		logrus.WithFields(logrus.Fields{
			"module": "gastos.gasto_categoria",
			"func":   "Create",
			"error":  err,
		}).Error("Error creando categoría")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error creando categoría", nil)), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write(utils.JSONResponse(http.StatusCreated, true, "Categoría creada exitosamente", obj))
}

// Listar godoc
// @Summary     Listar Gasto Categorías
// @Tags        GastoCategoria
// @Produce     json
// @Success     200  {object}  utils.SuccessResponse
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /gastos/gastoCategorias [get]
func (h *GastoCategoriaHandler) Listar(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	list, err := h.Service.GetAll()
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module": "gastos.gasto_categoria",
			"func":   "Listar",
			"error":  err,
		}).Error("Error listando categorías")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error obteniendo categorías", nil)), http.StatusInternalServerError)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Listado exitoso", list))
}

// GetByID godoc
// @Summary     Obtener Categoría por ID
// @Tags        GastoCategoria
// @Produce     json
// @Param       id  path      int  true  "ID de la categoría"
// @Success     200 {object}  utils.SuccessResponse
// @Failure     400 {object}  utils.ErrorResponse
// @Failure     404 {object}  utils.ErrorResponse
// @Router      /gastos/gastoCategoria/{id} [get]
func (h *GastoCategoriaHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", nil)), http.StatusBadRequest)
		return
	}

	obj, err := h.Service.GetByID(uint(id))
	if err != nil || obj == nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Categoría no encontrada", nil)), http.StatusNotFound)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Categoría encontrada", obj))
}

// Update godoc
// @Summary     Actualizar Categoría
// @Tags        GastoCategoria
// @Accept      json
// @Produce     json
// @Param       id    path      int                  true  "ID"
// @Param       body  body      modelGastoCategoria  true  "Datos actualizados"
// @Success     200   {object}  utils.SuccessResponse
// @Failure     400   {object}  utils.ErrorResponse
// @Failure     404   {object}  utils.ErrorResponse
// @Failure     500   {object}  utils.ErrorResponse
// @Router      /gastos/gastoCategoria/{id} [put]
func (h *GastoCategoriaHandler) Update(w http.ResponseWriter, r *http.Request) {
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

	var obj modelGastoCategoria
	if err := json.NewDecoder(r.Body).Decode(&obj); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "JSON inválido", nil)), http.StatusBadRequest)
		return
	}
	obj.ID = int(id)

	if err := h.Service.Update(&obj); err != nil {
		logrus.WithFields(logrus.Fields{
			"module": "gastos.gasto_categoria",
			"func":   "Update",
			"error":  err,
		}).Error("Error actualizando categoría")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error actualizando categoría", nil)), http.StatusInternalServerError)
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "Categoría actualizada correctamente", obj))
}

// Delete godoc
// @Summary     Eliminar Categoría
// @Tags        GastoCategoria
// @Produce     json
// @Param       id  path      int  true  "ID"
// @Success     200 {object}  utils.SuccessResponse
// @Failure     400 {object}  utils.ErrorResponse
// @Failure     404 {object}  utils.ErrorResponse
// @Failure     500 {object}  utils.ErrorResponse
// @Router      /gastos/gastoCategoria/{id} [delete]
func (h *GastoCategoriaHandler) Delete(w http.ResponseWriter, r *http.Request) {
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
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error eliminando categoría", nil)), http.StatusInternalServerError)
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "Categoría eliminada correctamente", map[string]uint{"id": uint(id)}))
}

// GetByName godoc
// @Summary     Obtener Categoría por nombre
// @Tags        GastoCategoria
// @Produce     json
// @Param       name  path      string  true  "Nombre de la categoría"
// @Success     200   {object}  utils.SuccessResponse
// @Failure     404   {object}  utils.ErrorResponse
// @Router      /gastos/gastoCategoria/name/{name} [get]
func (h *GastoCategoriaHandler) GetByName(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	name := chi.URLParam(r, "name")
	obj, err := h.Service.GetByName(name)
	if err != nil || obj == nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Categoría no encontrada", nil)), http.StatusNotFound)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Categoría encontrada", obj))
}

// ExistsByName godoc
// @Summary     Verificar existencia por nombre
// @Tags        GastoCategoria
// @Produce     json
// @Param       name  path      string  true  "Nombre de la categoría"
// @Success     200   {object}  utils.SuccessResponse
// @Router      /gastos/gastoCategoria/exists/{name} [get]
func (h *GastoCategoriaHandler) ExistsByName(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	name := chi.URLParam(r, "name")
	ok, err := h.Service.ExistsByName(name)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error verificando nombre", nil)), http.StatusInternalServerError)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Consulta de existencia exitosa", map[string]bool{"exists": ok}))
}

// GetActive godoc
// @Summary     Listar categorías activas
// @Tags        GastoCategoria
// @Produce     json
// @Success     200 {object} utils.SuccessResponse
// @Router      /gastos/gastoCategorias/activos [get]
func (h *GastoCategoriaHandler) GetActive(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	list, err := h.Service.GetActive()
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error obteniendo categorías activas", nil)), http.StatusInternalServerError)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Listado exitoso", list))
}
