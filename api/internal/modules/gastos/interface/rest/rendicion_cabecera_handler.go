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

type modelRendicionCabecera = models.RendicionCabecera

type RendicionCabeceraHandler struct {
	Service *usecase.RendicionCabeceraService
	Config  *config.Config
}

func NewRendicionCabeceraHandler(service *usecase.RendicionCabeceraService, cfg *config.Config) *RendicionCabeceraHandler {
	return &RendicionCabeceraHandler{Service: service, Config: cfg}
}

// Create godoc
// @Summary     Crear Rendición (cabecera)
// @Tags        RendicionCabecera
// @Accept      json
// @Produce     json
// @Param       body  body      modelRendicionCabecera  true  "Datos de cabecera"
// @Success     201   {object}  utils.SuccessResponse
// @Failure     400   {object}  utils.ErrorResponse
// @Failure     500   {object}  utils.ErrorResponse
// @Router      /gastos/rendiciones [post]
func (h *RendicionCabeceraHandler) Create(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var obj modelRendicionCabecera
	if err := json.NewDecoder(r.Body).Decode(&obj); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(
			http.StatusBadRequest, "JSON inválido",
			[]utils.ErrorDetail{{Field: "body", Message: err.Error()}},
		)), http.StatusBadRequest)
		return
	}

	if err := h.Service.Create(&obj); err != nil {
		logrus.WithFields(logrus.Fields{"module": "gastos.rendicion.cabecera", "func": "Create", "error": err}).Error("Error creando cabecera")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error creando cabecera", nil)), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write(utils.JSONResponse(http.StatusCreated, true, "Cabecera creada", obj))
}

// Listar godoc
// @Summary     Listar Rendiciones (cabecera)
// @Tags        RendicionCabecera
// @Produce     json
// @Success     200  {object}  utils.SuccessResponse
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /gastos/rendiciones [get]
func (h *RendicionCabeceraHandler) Listar(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	list, err := h.Service.GetAll()
	if err != nil {
		logrus.WithFields(logrus.Fields{"module": "gastos.rendicion.cabecera", "func": "Listar", "error": err}).Error("Error listando cabeceras")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error obteniendo rendiciones", nil)), http.StatusInternalServerError)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Listado exitoso", list))
}

// GetByID godoc
// @Summary     Obtener cabecera por ID
// @Tags        RendicionCabecera
// @Produce     json
// @Param       id  path      int  true  "ID"
// @Success     200 {object}  utils.SuccessResponse
// @Failure     400 {object}  utils.ErrorResponse
// @Failure     404 {object}  utils.ErrorResponse
// @Router      /gastos/rendiciones/{id} [get]
func (h *RendicionCabeceraHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	idParam := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", nil)), http.StatusBadRequest)
		return
	}

	obj, err := h.Service.GetByID(uint(id))
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Cabecera no encontrada", nil)), http.StatusNotFound)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Cabecera encontrada", obj))
}

// Update godoc
// @Summary     Actualizar cabecera
// @Tags        RendicionCabecera
// @Accept      json
// @Produce     json
// @Param       id    path      int                      true  "ID"
// @Param       body  body      modelRendicionCabecera   true  "Datos actualizados"
// @Success     200   {object}  utils.SuccessResponse
// @Failure     400   {object}  utils.ErrorResponse
// @Failure     404   {object}  utils.ErrorResponse
// @Failure     500   {object}  utils.ErrorResponse
// @Router      /gastos/rendiciones/{id} [put]
func (h *RendicionCabeceraHandler) Update(w http.ResponseWriter, r *http.Request) {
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

	var obj modelRendicionCabecera
	if err := json.NewDecoder(r.Body).Decode(&obj); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "JSON inválido", nil)), http.StatusBadRequest)
		return
	}
	obj.ID = int(id)

	if err := h.Service.Update(&obj); err != nil {
		logrus.WithFields(logrus.Fields{"module": "gastos.rendicion.cabecera", "func": "Update", "error": err}).Error("Error actualizando cabecera")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error actualizando cabecera", nil)), http.StatusInternalServerError)
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "Cabecera actualizada", obj))
}

// Delete godoc
// @Summary     Eliminar cabecera
// @Tags        RendicionCabecera
// @Produce     json
// @Param       id  path      int  true  "ID"
// @Success     200 {object}  utils.SuccessResponse
// @Failure     400 {object}  utils.ErrorResponse
// @Failure     404 {object}  utils.ErrorResponse
// @Failure     500 {object}  utils.ErrorResponse
// @Router      /gastos/rendiciones/{id} [delete]
func (h *RendicionCabeceraHandler) Delete(w http.ResponseWriter, r *http.Request) {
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
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error eliminando cabecera", nil)), http.StatusInternalServerError)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Cabecera eliminada", map[string]uint{"id": uint(id)}))
}

// GetByRequestNumber godoc
// @Summary     Obtener cabecera por Request Number
// @Tags        RendicionCabecera
// @Produce     json
// @Param       request_number  path      string  true  "Request Number"
// @Success     200 {object}  utils.SuccessResponse
// @Failure     404 {object}  utils.ErrorResponse
// @Router      /gastos/rendiciones/request/{request_number} [get]
func (h *RendicionCabeceraHandler) GetByRequestNumber(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	reqNumber := chi.URLParam(r, "request_number")
	obj, err := h.Service.GetByRequestNumber(reqNumber)
	if err != nil || obj == nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Cabecera no encontrada", nil)), http.StatusNotFound)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Cabecera encontrada", obj))
}
