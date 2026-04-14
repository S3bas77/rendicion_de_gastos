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

type UsuarioGruporHandler struct {
	Service *usecase.UsuarioGrupoService
	Config  *config.Config
}

func NewUsuarioGrupoHandler(service *usecase.UsuarioGrupoService, cfg *config.Config) *UsuarioGruporHandler {
	return &UsuarioGruporHandler{Service: service, Config: cfg}
}

// CreateUser godoc
// @Summary     Crea un usuario
// @Tags        UsuarioGrupos
// @Accept      json
// @Produce     json
// @Param       usuarioGrupo  body      models.UsuarioGrupo   true  "Datos de entrada"
// @Success     200      {object}  utils.SuccessResponse
// @Failure     400      {object}  utils.ErrorResponse
// @Failure     500      {object}  utils.ErrorResponse
// @Router      /admin/usuarioGrupo [post]
func (h *UsuarioGruporHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var variables models.UsuarioGrupo
	errBody := json.NewDecoder(r.Body).Decode(&variables)
	if errBody != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Request body no válido", nil)), http.StatusInternalServerError)
		return
	}
	err := h.Service.Create(&variables)

	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module": "services",
			"func":   "Create",
			"error":  err.Error(),
		}).Error("Error creandondo datos")

		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error creando datos", nil)), http.StatusInternalServerError)
		return
	}

	logrus.WithFields(logrus.Fields{
		"module":   "services",
		"func":     "Create",
		"cantidad": err,
	}).Info("Datos obtenidos correctamente")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Operación exitosa", variables))
}

// Listar godoc
// @Summary     Listar
// @Tags        UsuarioGrupos
// @Produce     json
// @Success     200      {object}  utils.SuccessResponse
// @Failure     500      {object}  utils.ErrorResponse
// @Router      /admin/usuarioGrupos [get]
func (h *UsuarioGruporHandler) Listar(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userList, err := h.Service.GetAll()

	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module": "services",
			"func":   "Listado",
			"error":  err.Error(),
		}).Error("Error obteniendo datos")

		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error obteniendo datos", nil)), http.StatusInternalServerError)
		return
	}

	logrus.WithFields(logrus.Fields{
		"module":   "services",
		"func":     "ListarUsuarioGrupos",
		"cantidad": err,
	}).Info("Datos obtenidos correctamente")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Operación exitosa", userList))
}

// GetByUsuarioID godoc
// @Summary     Obtener asociaciones usuario–grupo por ID de usuario
// @Tags        UsuarioGrupos
// @Produce     json
// @Param       usuario_id   path      int  true  "ID del usuario"
// @Success     200      {object}  utils.SuccessResponse
// @Failure     400      {object}  utils.ErrorResponse
// @Failure     500      {object}  utils.ErrorResponse
// @Router      /admin/usuarioGrupos/usuario/{usuario_id} [get]
func (h *UsuarioGruporHandler) GetByUsuarioID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "usuario_id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(
			http.StatusBadRequest,
			"ID inválido",
			[]utils.ErrorDetail{{Field: "id", Message: err.Error()}})), http.StatusBadRequest)
		return
	}

	relacion, err := h.Service.GetByUserID(uint(id))
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(
			http.StatusNotFound,
			"No encontrado",
			[]utils.ErrorDetail{{Field: "id", Message: err.Error()}})), http.StatusNotFound)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Operación exitosa", relacion))
}

// DeleteByUsuarioID godoc
// @Summary     Elimina todas las asociaciones usuario–grupo para un ID de usuario dado
// @Tags        UsuarioGrupos
// @Produce     json
// @Param       usuario_id   path      int  true  "ID del usuario"
// @Success     200      {object}  utils.SuccessResponse
// @Failure     400      {object}  utils.ErrorResponse
// @Failure     500      {object}  utils.ErrorResponse
// @Router      /admin/usuarioGrupos/usuario/{usuario_id} [delete]
func (h *UsuarioGruporHandler) DeleteByUsuarioID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "usuario_id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(
			http.StatusBadRequest,
			"ID inválido",
			[]utils.ErrorDetail{{Field: "usuario_id", Message: err.Error()}},
		)), http.StatusBadRequest)
		return
	}

	// Llamada al servicio para borrado en bloque
	if err := h.Service.DeleteByUserID(uint(id)); err != nil {
		logrus.WithFields(logrus.Fields{
			"module":  "services",
			"func":    "DeleteByUsuarioID",
			"usuario": id,
			"error":   err.Error(),
		}).Error("Error eliminando asociaciones usuario–grupo")

		http.Error(w, string(utils.JSONErrorResponse(
			http.StatusInternalServerError,
			"Error eliminando asociaciones",
			[]utils.ErrorDetail{{Field: "usuario_id", Message: err.Error()}},
		)), http.StatusInternalServerError)
		return
	}

	logrus.WithFields(logrus.Fields{
		"module":  "services",
		"func":    "DeleteByUsuarioID",
		"usuario": id,
	}).Info("Asociaciones eliminadas correctamente")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Asociaciones eliminadas", nil))
}

// GetUsuarioConMenosAsignaciones godoc
// @Summary     Obtener el usuario con menos asignaciones en un grupo
// @Tags        UsuarioGrupos
// @Produce     json
// @Param       grupo_id   path      int  true  "ID del grupo"
// @Success     200       {object}  utils.SuccessResponse
// @Failure     400       {object}  utils.ErrorResponse
// @Failure     500       {object}  utils.ErrorResponse
// @Router      /admin/usuarioGrupos/menosAsignaciones/{grupo_id} [get]
func (h *UsuarioGruporHandler) GetUsuarioConMenosAsignaciones(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	grupoIDParam := chi.URLParam(r, "grupo_id")
	grupoID, err := strconv.ParseUint(grupoIDParam, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(
			http.StatusBadRequest,
			"ID de grupo inválido",
			[]utils.ErrorDetail{{Field: "grupo_id", Message: err.Error()}})), http.StatusBadRequest)
		return
	}

	usuario, err := h.Service.GetUsuarioConMenosAsignaciones(uint(grupoID))
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(
			http.StatusNotFound,
			"Usuario no encontrado",
			[]utils.ErrorDetail{{Field: "grupo_id", Message: err.Error()}})), http.StatusNotFound)
		return
	}

	// Suponiendo que tu respuesta es un objeto con la estructura de éxito.
	w.Write(utils.JSONResponse(http.StatusOK, true, "Operación exitosa", usuario))
}
