package rest

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/adm/application/usecase"
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/utils"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/sirupsen/logrus"
)

type modelRol = models.Rol

type RolHandler struct {
	Service *usecase.RolService
	Config  *config.Config
}

func NewRolHandler(service *usecase.RolService, cfg *config.Config) *RolHandler {
	return &RolHandler{Service: service, Config: cfg}
}

// Create godoc
// @Summary     Crear Rol
// @Tags        Rol
// @Accept      json
// @Produce     json
// @Param       rol  body      modelRol  true  "Datos del rol"
// @Success     201  {object}  utils.SuccessResponse
// @Failure     400  {object}  utils.ErrorResponse
// @Failure     409  {object}  utils.ErrorResponse   // 👈 agrega 409 en swagger
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /admin/rol [post]
func (h *RolHandler) Create(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var rol modelRol
	if err := json.NewDecoder(r.Body).Decode(&rol); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "JSON inválido", []utils.ErrorDetail{
			{Field: "body", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	if err := h.Service.Create(&rol); err != nil {
		// Duplicado → 409 Conflict
		if errors.Is(err, usecase.ErrRolDuplicado) {
			http.Error(w, string(utils.JSONErrorResponse(
				http.StatusConflict,
				"El rol ya existe",
				[]utils.ErrorDetail{{Field: "nombre", Message: "Ya se encuentra registrado"}},
			)), http.StatusConflict)
			return
		}

		logrus.WithFields(logrus.Fields{"func": "Create", "error": err}).Error("Error creando rol")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error creando rol", []utils.ErrorDetail{
			{Field: "create", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write(utils.JSONResponse(http.StatusCreated, true, "Rol creado exitosamente", rol))
}

// Listar godoc
// @Summary     Listar roles
// @Tags        Rol
// @Produce     json
// @Success     200  {object}  utils.SuccessResponse
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /admin/roles [get]
func (h *RolHandler) Listar(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	list, err := h.Service.GetAll()
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "Listar", "error": err}).Error("Error listando roles")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error listando roles", nil)), http.StatusInternalServerError)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Listado exitoso", list))
}

// GetByID godoc
// @Summary     Obtener rol por ID
// @Tags        Rol
// @Produce     json
// @Param       id  path      int  true  "ID del rol"
// @Success     200  {object}  utils.SuccessResponse
// @Failure     400  {object}  utils.ErrorResponse
// @Failure     404  {object}  utils.ErrorResponse
// @Router      /admin/rol/{id} [get]
func (h *RolHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	rol, err := h.Service.GetByID(uint(id))
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Rol no encontrado", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})), http.StatusNotFound)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Rol encontrado", rol))
}

// Update godoc
// @Summary     Actualizar rol
// @Tags        Rol
// @Accept      json
// @Produce     json
// @Param       id   path      int        true  "ID del rol"
// @Param       rol  body      modelRol   true  "Datos a actualizar"
// @Success     200  {object}  utils.SuccessResponse
// @Failure     400  {object}  utils.ErrorResponse
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /admin/rol/{id} [put]
func (h *RolHandler) Update(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	var rol modelRol
	if err := json.NewDecoder(r.Body).Decode(&rol); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "JSON inválido", []utils.ErrorDetail{
			{Field: "body", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	rol.ID = int(id)
	if err := h.Service.Update(&rol); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error actualizando rol", []utils.ErrorDetail{
			{Field: "update", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Rol actualizado correctamente", rol))
}

// Delete godoc
// @Summary     Eliminar rol
// @Tags        Rol
// @Produce     json
// @Param       id  path      int  true  "ID del rol"
// @Success     200  {object}  utils.SuccessResponse
// @Failure     400  {object}  utils.ErrorResponse
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /admin/rol/{id} [delete]
func (h *RolHandler) Delete(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	idStr := chi.URLParam(r, "id")
	id64, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}
	id := uint(id64)

	if _, err := h.Service.GetByID(id); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Rol no encontrado", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})), http.StatusNotFound)
		return
	}

	if err := h.Service.Delete(id); err != nil {
		// 🚫 rol asignado a grupo → 409
		if errors.Is(err, usecase.ErrRolAsignadoAGrupo) {
			http.Error(w, string(utils.JSONErrorResponse(
				http.StatusConflict,
				"No se puede eliminar el rol porque está asignado a uno o más grupos. Quite esa asignación e inténtelo nuevamente.",
				[]utils.ErrorDetail{{Field: "delete", Message: err.Error()}},
			)), http.StatusConflict)
			return
		}
		// Puertos no inyectados (config)
		if errors.Is(err, usecase.ErrRolPermisoPortNil) || errors.Is(err, usecase.ErrGrupoRolPortNil) {
			http.Error(w, string(utils.JSONErrorResponse(
				http.StatusInternalServerError,
				"Error del servidor: configuración incompleta",
				[]utils.ErrorDetail{{Field: "delete", Message: err.Error()}},
			)), http.StatusInternalServerError)
			return
		}

		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error eliminando rol", []utils.ErrorDetail{
			{Field: "delete", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "Rol eliminado correctamente", map[string]uint{"id": id}))
}
