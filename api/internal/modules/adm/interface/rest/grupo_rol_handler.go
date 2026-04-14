package rest

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/adm/application/usecase"
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/utils"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/sirupsen/logrus"
)

type modelGrupoRol = models.GrupoRol

type GrupoRolHandler struct {
	Service *usecase.GrupoRolService
	Config  *config.Config
}

func NewGrupoRolHandler(service *usecase.GrupoRolService, cfg *config.Config) *GrupoRolHandler {
	return &GrupoRolHandler{Service: service, Config: cfg}
}

// Create godoc
// @Summary     Crear GrupoRol
// @Tags        GrupoRol
// @Accept      json
// @Produce     json
// @Param       grupoRol  body      modelGrupoRol  true  "Datos del grupo rol"
// @Success     201       {object}  utils.SuccessResponse
// @Failure     400       {object}  utils.ErrorResponse
// @Failure     500       {object}  utils.ErrorResponse
// @Router      /admin/grupoRol [post]
func (h *GrupoRolHandler) Create(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var obj modelGrupoRol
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
			"func":  "Create",
			"error": err,
		}).Error("Error creando grupo rol")

		http.Error(w, string(utils.JSONErrorResponse(
			http.StatusInternalServerError,
			"Error creando grupo rol",
			[]utils.ErrorDetail{{Field: "create", Message: err.Error()}},
		)), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write(utils.JSONResponse(http.StatusCreated, true, "GrupoRol creado exitosamente", obj))
}

// GetAll godoc
// @Summary     Listar GrupoRol
// @Tags        GrupoRol
// @Produce     json
// @Success     200  {object}  utils.SuccessResponse
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /admin/grupoRoles [get]
func (h *GrupoRolHandler) Listar(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	list, err := h.Service.GetAll()
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "Listar", "error": err}).Error("Error listando grupo roles")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error obteniendo grupo roles", nil)), http.StatusInternalServerError)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Listado exitoso", list))
}

// GetByID godoc
// @Summary     Obtener GrupoRol por ID
// @Tags        GrupoRol
// @Produce     json
// @Param       id  path      int  true  "ID del GrupoRol"
// @Success     200 {object}  utils.SuccessResponse
// @Failure     400 {object}  utils.ErrorResponse
// @Failure     404 {object}  utils.ErrorResponse
// @Router      /admin/grupoRol/{id} [get]
func (h *GrupoRolHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", nil)), http.StatusBadRequest)
		return
	}

	obj, err := h.Service.GetByID(uint(id))
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "GrupoRol no encontrado", nil)), http.StatusNotFound)
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "GrupoRol encontrado", obj))
}

// Update godoc
// @Summary     Actualizar GrupoRol
// @Tags        GrupoRol
// @Accept      json
// @Produce     json
// @Param       id        path      int            true  "ID del GrupoRol"
// @Param       grupoRol  body      modelGrupoRol  true  "Datos actualizados"
// @Success     200       {object}  utils.SuccessResponse
// @Failure     400       {object}  utils.ErrorResponse
// @Failure     404       {object}  utils.ErrorResponse
// @Failure     500       {object}  utils.ErrorResponse
// @Router      /admin/grupoRol/{id} [put]
func (h *GrupoRolHandler) Update(w http.ResponseWriter, r *http.Request) {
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

	var obj modelGrupoRol
	if err := json.NewDecoder(r.Body).Decode(&obj); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "JSON inválido", nil)), http.StatusBadRequest)
		return
	}
	obj.ID = int(id)

	if err := h.Service.Update(&obj); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error actualizando GrupoRol", nil)), http.StatusInternalServerError)
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "GrupoRol actualizado correctamente", obj))
}

// Delete godoc
// @Summary     Eliminar GrupoRol
// @Tags        GrupoRol
// @Produce     json
// @Param       id  path      int  true  "ID del GrupoRol"
// @Success     200 {object}  utils.SuccessResponse
// @Failure     400 {object}  utils.ErrorResponse
// @Failure     404 {object}  utils.ErrorResponse
// @Failure     500 {object}  utils.ErrorResponse
// @Router      /admin/grupoRol/{id} [delete]
func (h *GrupoRolHandler) Delete(w http.ResponseWriter, r *http.Request) {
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
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error eliminando GrupoRol", nil)), http.StatusInternalServerError)
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "GrupoRol eliminado correctamente", map[string]uint{"id": uint(id)}))
}

// GetByGrupoID godoc
// @Summary     Obtener asociaciones upor ID de Rol
// @Tags        GrupoRol
// @Produce     json
// @Param       grupo_id   path      int  true  "ID del Rol"
// @Success     200      {object}  utils.SuccessResponse
// @Failure     400      {object}  utils.ErrorResponse
// @Failure     500      {object}  utils.ErrorResponse
// @Router      /admin/grupoRol/grupo/{grupo_id} [get]
func (h *GrupoRolHandler) GetByGrupoID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "grupo_id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(
			http.StatusBadRequest,
			"ID inválido",
			[]utils.ErrorDetail{{Field: "id", Message: err.Error()}})), http.StatusBadRequest)
		return
	}

	relacion, err := h.Service.GetByGrupoID(uint(id))
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(
			http.StatusNotFound,
			"No encontrado",
			[]utils.ErrorDetail{{Field: "id", Message: err.Error()}})), http.StatusNotFound)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Operación exitosa", relacion))
}

// DeleteByRolID godoc
// @Summary     Elimina todas las asociaciones para un ID de rol
// @Tags        GrupoRol
// @Produce     json
// @Param       grupo_id   path      int  true  "ID del rol"
// @Success     200      {object}  utils.SuccessResponse
// @Failure     400      {object}  utils.ErrorResponse
// @Failure     500      {object}  utils.ErrorResponse
// @Router      /admin/grupoRol/grupo/{grupo_id} [delete]
func (h *GrupoRolHandler) DeleteByGrupoID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "grupo_id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(
			http.StatusBadRequest,
			"ID inválido",
			[]utils.ErrorDetail{{Field: "grupo_id", Message: err.Error()}},
		)), http.StatusBadRequest)
		return
	}

	// Llamada al servicio para borrado en bloque
	if err := h.Service.DeleteByGrupoID(uint(id)); err != nil {

		http.Error(w, string(utils.JSONErrorResponse(
			http.StatusInternalServerError,
			"Error eliminando asociaciones",
			[]utils.ErrorDetail{{Field: "grupo_id", Message: err.Error()}},
		)), http.StatusInternalServerError)
		return
	}

	logrus.WithFields(logrus.Fields{
		"module": "services",
		"func":   "DeleteByGrupoID",
		"role":   id,
	}).Info("Asociaciones eliminadas correctamente")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Asociaciones eliminadas", nil))
}
