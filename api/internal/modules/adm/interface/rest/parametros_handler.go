package rest

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/adm/application/usecase"
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/utils"
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/sirupsen/logrus"
)

// Alias de modelo para mejorar la legibilidad
type modelParametro = models.Parametros

type ParametrosHandler struct {
	Service *usecase.ParametrosService
	Config  *config.Config
}

// NewParametrosHandler inicializa el controlador con el servicio y la configuración
func NewParametrosHandler(service *usecase.ParametrosService, cfg *config.Config) *ParametrosHandler {
	return &ParametrosHandler{Service: service, Config: cfg}
}

// Create
// @Summary     Crear parámetro
// @Tags        Parametro
// @Accept      json
// @Produce     json
// @Param       parametro body modelParametro true "Datos de entrada"
// @Success     201 {object} utils.SuccessResponse
// @Failure     400 {object} utils.ErrorResponse
// @Failure     500 {object} utils.ErrorResponse
// @Router      /admin/parametro [post]
func (h *ParametrosHandler) Create(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var obj modelParametro
	if err := json.NewDecoder(r.Body).Decode(&obj); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Create", "error": err}).Error("JSON inválido")
		utils.WriteJSONError(w, http.StatusBadRequest, "JSON inválido", []utils.ErrorDetail{
			{Field: "crbodyeate", Message: err.Error()},
		})
		return
	}

	if err := h.Service.Create(&obj); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Create", "error": err}).Error("Error creando parámetro")
		utils.WriteJSONError(w, http.StatusInternalServerError, "Error creando parámetro", []utils.ErrorDetail{
			{Field: "create", Message: err.Error()},
		})
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write(utils.JSONResponse(http.StatusCreated, true, "Parámetro creado exitosamente", obj))
}

// Listar
// @Summary     Listar parámetros
// @Tags        Parametro
// @Produce     json
// @Success     200 {object} utils.SuccessResponse
// @Failure     500 {object} utils.ErrorResponse
// @Router      /admin/parametros [get]
func (h *ParametrosHandler) Listar(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	list, err := h.Service.GetAll()
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "Listar", "error": err}).Error("Error obteniendo parámetros")
		utils.WriteJSONError(w, http.StatusInternalServerError, "Error obteniendo parámetro", []utils.ErrorDetail{
			{Field: "obtener", Message: err.Error()},
		})
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "Listado exitoso", list))
}

// GetByID
// @Summary     Obtener parámetro por ID
// @Tags        Parametro
// @Produce     json
// @Param       id path int true "ID del parámetro"
// @Success     200 {object} utils.SuccessResponse
// @Failure     400 {object} utils.ErrorResponse
// @Failure     404 {object} utils.ErrorResponse
// @Router      /admin/parametro/{id} [get]
func (h *ParametrosHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "GetByID", "error": err}).Error("ID inválido")
		utils.WriteJSONError(w, http.StatusBadRequest, "ID inválido", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})
		return
	}

	obj, err := h.Service.GetByID(uint(id))
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "GetByID", "error": err}).Warn("Parámetro no encontrado")
		utils.WriteJSONError(w, http.StatusInternalServerError, "Parametro no encontrado", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "Parámetro encontrado", obj))
}

// GetByGrupo
// @Summary     Obtener parámetros por grupo
// @Tags        Parametro
// @Produce     json
// @Param       grupo path string true "Código del grupo de parámetros"
// @Success     200 {object} utils.SuccessResponse
// @Failure     400 {object} utils.ErrorResponse
// @Failure     404 {object} utils.ErrorResponse
// @Router      /admin/parametros/grupo/{grupo} [get]
func (h *ParametrosHandler) GetByGrupo(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	grupo := chi.URLParam(r, "grupo")
	if grupo == "" {
		utils.WriteJSONError(w, http.StatusBadRequest, "Grupo requerido", []utils.ErrorDetail{
			{Field: "grupo", Message: "Debe proporcionar un código de grupo"},
		})
		return
	}

	list, err := h.Service.FindByGrupo(grupo)
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "GetByGrupo", "error": err}).Error("Error obteniendo parámetros por grupo")
		utils.WriteJSONError(w, http.StatusBadRequest, "Error obteniendo parámetros", []utils.ErrorDetail{
			{Field: "grupo", Message: err.Error()}})
		return
	}

	if len(list) == 0 {
		logrus.WithFields(logrus.Fields{"func": "GetByGrupo"}).Warn("No se encontraron parámetros para el grupo")
		utils.WriteJSONError(w, http.StatusNotFound, "No se encontraron parámetros para el grupo", []utils.ErrorDetail{
			{Field: "grupo", Message: grupo}})
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "Parámetros encontrados", list))
}

// Update
// @Summary     Actualizar parámetro por ID
// @Tags        Parametro
// @Accept      json
// @Produce     json
// @Param       id path int true "ID del parámetro"
// @Param       parametro body modelParametro true "Datos actualizados"
// @Success     200 {object} utils.SuccessResponse
// @Failure     400 {object} utils.ErrorResponse
// @Failure     500 {object} utils.ErrorResponse
// @Router      /admin/parametro/{id} [put]
func (h *ParametrosHandler) Update(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "Update", "error": err}).Error("ID inválido")
		utils.WriteJSONError(w, http.StatusBadRequest, "ID inválido", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()}})
		return
	}

	var obj modelParametro
	if err := json.NewDecoder(r.Body).Decode(&obj); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Update", "error": err}).Error("JSON inválido")
		utils.WriteJSONError(w, http.StatusBadRequest, "JSON inválido", []utils.ErrorDetail{
			{Field: "body", Message: err.Error()}})
		return
	}
	obj.ID = int(id)

	if err := h.Service.Update(context.Background(), &obj); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Update", "error": err}).Error("Error actualizando parámetro")
		utils.WriteJSONError(w, http.StatusInternalServerError, "Error actualizando parámetro", []utils.ErrorDetail{
			{Field: "update", Message: err.Error()}})
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "Parámetro actualizado correctamente", obj))
}

// Delete
// @Summary     Eliminar parámetro por ID
// @Tags        Parametro
// @Produce     json
// @Param       id path int true "ID del parámetro"
// @Success     200 {object} utils.SuccessResponse
// @Failure     404 {object} utils.ErrorResponse
// @Failure     500 {object} utils.ErrorResponse
// @Router      /admin/parametro/{id} [delete]
func (h *ParametrosHandler) Delete(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "Delete", "error": err}).Error("ID inválido")
		utils.WriteJSONError(w, http.StatusBadRequest, "Parámetro no encontrado", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()}})

		return
	}

	if err := h.Service.Delete(uint(id)); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Delete", "error": err}).Error("Error eliminando parámetro")
		utils.WriteJSONError(w, http.StatusNotFound, "Error eliminando parámetro", []utils.ErrorDetail{
			{Field: "delete", Message: err.Error()}})
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "Parámetro eliminado correctamente", map[string]uint{"id": uint(id)}))
}

// GetByCode
// @Summary     Obtener parámetros por codigo
// @Tags        Parametro
// @Produce     json
// @Param       codigo path string true "Código de parámetros"
// @Success     200 {object} utils.SuccessResponse
// @Failure     400 {object} utils.ErrorResponse
// @Failure     404 {object} utils.ErrorResponse
// @Router      /admin/parametros/codigo/{codigo} [get]
func (h *ParametrosHandler) GetByCode(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	codigo := chi.URLParam(r, "codigo")
	if codigo == "" {
		utils.WriteJSONError(w, http.StatusBadRequest, "Codigo requerido", []utils.ErrorDetail{
			{Field: "grupo", Message: "Debe proporcionar codigo de parametro"},
		})
		return
	}
	obj, err := h.Service.GetByCodigo(codigo)
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "GetByID", "error": err}).Warn("Parámetro no encontrado")
		utils.WriteJSONError(w, http.StatusInternalServerError, "Parametro no encontrado", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "Parámetro encontrado", obj))
}
