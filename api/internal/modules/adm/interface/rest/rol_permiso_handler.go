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

type modelRolPermiso = models.RolPermiso

type RolPermisoHandler struct {
	Service *usecase.RolPermisoService
	Config  *config.Config
}

func NewRolPermisoHandler(service *usecase.RolPermisoService, cfg *config.Config) *RolPermisoHandler {
	return &RolPermisoHandler{Service: service, Config: cfg}
}

// Create godoc
// @Summary     Crear RolPermiso
// @Tags        RolPermiso
// @Accept      json
// @Produce     json
// @Param       rolPermiso  body      modelRolPermiso  true  "Datos de entrada"
// @Success     201         {object}  utils.SuccessResponse
// @Failure     400         {object}  utils.ErrorResponse
// @Failure     500         {object}  utils.ErrorResponse
// @Router      /admin/rolPermiso [post]
func (h *RolPermisoHandler) Create(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var obj modelRolPermiso
	if err := json.NewDecoder(r.Body).Decode(&obj); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "JSON inválido", nil)), http.StatusBadRequest)
		return
	}

	if err := h.Service.Create(&obj); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Create", "error": err}).Error("Error creando rol-permiso")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error creando rol-permiso", []utils.ErrorDetail{
			{Field: "create", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write(utils.JSONResponse(http.StatusCreated, true, "RolPermiso creado exitosamente", obj))
}

// GetAll godoc
// @Summary     Listar RolPermiso
// @Tags        RolPermiso
// @Produce     json
// @Success     200  {object}  utils.SuccessResponse
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /admin/rolesPermisos [get]
func (h *RolPermisoHandler) Listar(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	list, err := h.Service.GetAll()
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "Listar", "error": err}).Error("Error listando roles-permisos")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error obteniendo roles-permisos", nil)), http.StatusInternalServerError)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Listado exitoso", list))
}

// GetByID godoc
// @Summary     Obtener RolPermiso por ID
// @Tags        RolPermiso
// @Produce     json
// @Param       id  path      int  true  "ID del RolPermiso"
// @Success     200 {object}  utils.SuccessResponse
// @Failure     400 {object}  utils.ErrorResponse
// @Failure     404 {object}  utils.ErrorResponse
// @Router      /admin/rolPermiso/{id} [get]
func (h *RolPermisoHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", nil)), http.StatusBadRequest)
		return
	}

	obj, err := h.Service.GetByID(uint(id))
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "RolPermiso no encontrado", nil)), http.StatusNotFound)
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "RolPermiso encontrado", obj))
}

// Update godoc
// @Summary     Actualizar RolPermiso
// @Tags        RolPermiso
// @Accept      json
// @Produce     json
// @Param       id          path      int             true  "ID del RolPermiso"
// @Param       rolPermiso  body      modelRolPermiso true  "Datos actualizados"
// @Success     200         {object}  utils.SuccessResponse
// @Failure     400         {object}  utils.ErrorResponse
// @Failure     404         {object}  utils.ErrorResponse
// @Failure     500         {object}  utils.ErrorResponse
// @Router      /admin/rolPermiso/{id} [put]
func (h *RolPermisoHandler) Update(w http.ResponseWriter, r *http.Request) {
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

	var obj modelRolPermiso
	if err := json.NewDecoder(r.Body).Decode(&obj); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "JSON inválido", nil)), http.StatusBadRequest)
		return
	}
	obj.ID = int(id)

	if err := h.Service.Update(&obj); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error actualizando RolPermiso", nil)), http.StatusInternalServerError)
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "RolPermiso actualizado correctamente", obj))
}

// Delete godoc
// @Summary     Eliminar RolPermiso
// @Tags        RolPermiso
// @Produce     json
// @Param       id  path      int  true  "ID del RolPermiso"
// @Success     200 {object}  utils.SuccessResponse
// @Failure     400 {object}  utils.ErrorResponse
// @Failure     404 {object}  utils.ErrorResponse
// @Failure     500 {object}  utils.ErrorResponse
// @Router      /admin/rolPermiso/{id} [delete]
func (h *RolPermisoHandler) Delete(w http.ResponseWriter, r *http.Request) {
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
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error eliminando RolPermiso", nil)), http.StatusInternalServerError)
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "RolPermiso eliminado correctamente", map[string]uint{"id": uint(id)}))
}

// GetByRolID godoc
// @Summary     Obtener asociaciones upor ID de Rol
// @Tags        RolPermiso
// @Produce     json
// @Param       rol_id   path      int  true  "ID del Rol"
// @Success     200      {object}  utils.SuccessResponse
// @Failure     400      {object}  utils.ErrorResponse
// @Failure     500      {object}  utils.ErrorResponse
// @Router      /admin/rolPermiso/rol/{rol_id} [get]
func (h *RolPermisoHandler) GetByRolID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "rol_id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(
			http.StatusBadRequest,
			"ID inválido",
			[]utils.ErrorDetail{{Field: "id", Message: err.Error()}})), http.StatusBadRequest)
		return
	}

	relacion, err := h.Service.GetByRolID(uint(id))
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
// @Tags        RolPermiso
// @Produce     json
// @Param       rol_id   path      int  true  "ID del rol"
// @Success     200      {object}  utils.SuccessResponse
// @Failure     400      {object}  utils.ErrorResponse
// @Failure     500      {object}  utils.ErrorResponse
// @Router      /admin/rolPermiso/rol/{rol_id} [delete]
func (h *RolPermisoHandler) DeleteByRolID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "rol_id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(
			http.StatusBadRequest,
			"ID inválido",
			[]utils.ErrorDetail{{Field: "rol_id", Message: err.Error()}},
		)), http.StatusBadRequest)
		return
	}

	// Llamada al servicio para borrado en bloque
	if err := h.Service.DeleteByRolID(uint(id)); err != nil {

		http.Error(w, string(utils.JSONErrorResponse(
			http.StatusInternalServerError,
			"Error eliminando asociaciones",
			[]utils.ErrorDetail{{Field: "rol_id", Message: err.Error()}},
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
