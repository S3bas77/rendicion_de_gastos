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

type modelPermiso = models.Permiso

type PermisoHandler struct {
	Service *usecase.PermisoService
	Config  *config.Config
}

func NewPermisoHandler(service *usecase.PermisoService, cfg *config.Config) *PermisoHandler {
	return &PermisoHandler{Service: service, Config: cfg}
}

// Create godoc
// @Summary     Crear permiso
// @Tags        Permisos
// @Accept      json
// @Produce     json
// @Param       permiso  body      modelPermiso  true  "Datos de entrada"
// @Success     201      {object}  utils.SuccessResponse
// @Failure     400      {object}  utils.ErrorResponse
// @Failure     500      {object}  utils.ErrorResponse
// @Router      /admin/permiso [post]
func (h *PermisoHandler) Create(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var p modelPermiso
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "Request inválido", nil)), http.StatusBadRequest)
		return
	}
	if err := h.Service.Create(&p); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Create", "error": err}).Error("Error creando")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error creando", nil)), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
	w.Write(utils.JSONResponse(http.StatusCreated, true, "Permiso creado correctamente", p))
}

// GetByID godoc
// @Summary     Obtener permiso por ID
// @Tags        Permisos
// @Produce     json
// @Param       id   path      int  true  "ID del permiso"
// @Success     200  {object}  utils.SuccessResponse
// @Failure     400  {object}  utils.ErrorResponse
// @Failure     404  {object}  utils.ErrorResponse
// @Router      /admin/permiso/{id} [get]
func (h *PermisoHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "id")
	id, err := utils.ParseUintParam(idParam)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	permiso, err := h.Service.GetByID(id)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"func":  "GetByID",
			"error": err,
		}).Error("Permiso no encontrado")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Permiso no encontrado", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})), http.StatusNotFound)
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "Operación exitosa", permiso))
}

// GetPermisosByUserName godoc
// @Summary     Obtener permisos por username
// @Tags        Permisos
// @Produce     json
// @Param       username   path      string   true  "Username del usuario"
// @Success     200        {object}  utils.SuccessResponse
// @Failure     404        {object}  utils.ErrorResponse  "Usuario no encontrado"
// @Failure     500        {object}  utils.ErrorResponse  "Error interno"
// @Router      /admin/permisos/user/{username} [get]
func (h *PermisoHandler) GetPermisosByUserName(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	username := chi.URLParam(r, "username")

	permisos, err := h.Service.GetPermisos(username)
	if err != nil {
		logEntry := logrus.WithFields(logrus.Fields{
			"func":     "GetPermisosByUserName",
			"username": username,
			"error":    err.Error(),
		})

		if err.Error() == "usuario no found" {
			logEntry.Warn("Usuario no encontrado")
			http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Usuario no encontrado", []utils.ErrorDetail{
				{Field: "username", Message: "El usuario no existe o no tiene permisos asignados"},
			})), http.StatusNotFound)
			return
		}

		logEntry.Error("Error interno al obtener permisos")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error interno", []utils.ErrorDetail{
			{Field: "internal", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}

	logrus.WithFields(logrus.Fields{
		"func":     "GetPermisosByUserName",
		"username": username,
		"count":    len(permisos),
	}).Info("Permisos obtenidos correctamente")

	w.WriteHeader(http.StatusOK)
	w.Write(utils.JSONResponse(http.StatusOK, true, "Permisos obtenidos correctamente", permisos))
}

// Update godoc
// @Summary     Actualizar permiso
// @Tags        Permisos
// @Accept      json
// @Produce     json
// @Param       id      path      int           true  "ID del permiso"
// @Param       permiso body      modelPermiso  true  "Datos actualizados"
// @Success     200     {object}  utils.SuccessResponse
// @Failure     400     {object}  utils.ErrorResponse
// @Failure     500     {object}  utils.ErrorResponse
// @Router      /admin/permiso/{id} [put]
func (h *PermisoHandler) Update(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", nil)), http.StatusBadRequest)
		return
	}
	var p modelPermiso
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "JSON inválido", nil)), http.StatusBadRequest)
		return
	}
	p.ID = int(id)
	if err := h.Service.UpdateByID(&p); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Update", "error": err}).Error("Error actualizando")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error actualizando", nil)), http.StatusInternalServerError)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Actualizado correctamente", p))
}

// Delete godoc
// @Summary     Eliminar permiso
// @Tags        Permisos
// @Produce     json
// @Param       id  path      int  true  "ID del permiso"
// @Success     200  {object}  utils.SuccessResponse
// @Failure     400  {object}  utils.ErrorResponse
// @Failure     404  {object}  utils.ErrorResponse
// @Router      /admin/permiso/{id} [delete]
func (h *PermisoHandler) Delete(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", nil)), http.StatusBadRequest)
		return
	}

	// Validar existencia
	_, err = h.Service.GetByID(uint(id))
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Registro no encontrado", nil)), http.StatusNotFound)
		return
	}

	if err := h.Service.DeleteByID(uint(id)); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Delete", "error": err}).Error("Error eliminando")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error eliminando", nil)), http.StatusInternalServerError)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Eliminado correctamente", map[string]uint{"id": uint(id)}))
}

// Listar godoc
// @Summary     Listar permisos
// @Tags        Permisos
// @Produce     json
// @Success     200  {object}  utils.SuccessResponse
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /admin/permisos [get]
func (h *PermisoHandler) Listar(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	list, err := h.Service.GetAll()
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"func":  "Listar",
			"error": err.Error(),
		}).Error("Error obteniendo permisos")

		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error obteniendo permisos", []utils.ErrorDetail{
			{Field: "permiso", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}

	logrus.WithFields(logrus.Fields{
		"func":     "Listar",
		"cantidad": len(list),
	}).Info("Permisos obtenidos correctamente")

	w.Write(utils.JSONResponse(http.StatusOK, true, "Permisos obtenidos correctamente", list))
}
