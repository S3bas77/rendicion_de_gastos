package rest

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/gastos/application/usecase"
	"GoTest/internal/modules/gastos/domain/models"
	"GoTest/internal/utils"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/sirupsen/logrus"
)

type modelRendicionDetalle = models.RendicionDetalle

type RendicionDetalleHandler struct {
	Service *usecase.RendicionDetalleService
	Config  *config.Config
}

func NewRendicionDetalleHandler(service *usecase.RendicionDetalleService, cfg *config.Config) *RendicionDetalleHandler {
	return &RendicionDetalleHandler{Service: service, Config: cfg}
}

// Create godoc
// @Summary     Crear Rendición (detalle)
// @Tags        RendicionDetalle
// @Accept      json
// @Produce     json
// @Param       body  body      modelRendicionDetalle  true  "Datos de detalle"
// @Success     201   {object}  utils.SuccessResponse
// @Failure     400   {object}  utils.ErrorResponse
// @Failure     500   {object}  utils.ErrorResponse
// @Router      /gastos/rendiciones/detalle [post]
func (h *RendicionDetalleHandler) Create(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var obj modelRendicionDetalle
	if err := json.NewDecoder(r.Body).Decode(&obj); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "JSON inválido", nil)), http.StatusBadRequest)
		return
	}

	if err := h.Service.Create(&obj); err != nil {
		// Log enriquecido
		fields := logrus.Fields{
			"module": "gastos.rendicion.detalle",
			"func":   "Create",
			"error":  err,
		}

		// Si es error de Postgres (pgx), exponemos sqlstate/constraint
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			fields["sqlstate"] = pgErr.Code
			fields["constraint"] = pgErr.ConstraintName
			fields["table"] = pgErr.TableName
			fields["detail"] = pgErr.Detail
			logrus.WithFields(fields).Error("Error creando detalle")

			w.WriteHeader(http.StatusInternalServerError)
			w.Write(utils.JSONErrorResponse(
				http.StatusInternalServerError,
				"Error creando detalle",
				[]utils.ErrorDetail{
					{Field: "sqlstate", Message: pgErr.Code},             // ej. 23503
					{Field: "constraint", Message: pgErr.ConstraintName}, // ej. rendicion_detalle_rendicion_cabecera_id_fkey
					{Field: "detail", Message: pgErr.Detail},             // texto de detalle de PG
				},
			))
			return
		}

		// Otros errores (no-PG): devolvemos el mensaje directo
		logrus.WithFields(fields).Error("Error creando detalle")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(utils.JSONErrorResponse(
			http.StatusInternalServerError,
			"Error creando detalle",
			[]utils.ErrorDetail{{Field: "create", Message: err.Error()}},
		))
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write(utils.JSONResponse(http.StatusCreated, true, "Detalle creado", obj))
}

// Listar godoc
// @Summary     Listar detalles
// @Tags        RendicionDetalle
// @Produce     json
// @Success     200  {object}  utils.SuccessResponse
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /gastos/rendiciones/detalle [get]
func (h *RendicionDetalleHandler) Listar(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	list, err := h.Service.GetAll()
	if err != nil {
		logrus.WithFields(logrus.Fields{"module": "gastos.rendicion.detalle", "func": "Listar", "error": err}).Error("Error listando detalles")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error obteniendo detalles", nil)), http.StatusInternalServerError)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Listado exitoso", list))
}

// GetByID godoc
// @Summary     Obtener detalle por ID
// @Tags        RendicionDetalle
// @Produce     json
// @Param       id  path      int  true  "ID"
// @Success     200 {object}  utils.SuccessResponse
// @Failure     400 {object}  utils.ErrorResponse
// @Failure     404 {object}  utils.ErrorResponse
// @Router      /gastos/rendiciones/detalle/{id} [get]
func (h *RendicionDetalleHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	idParam := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", nil)), http.StatusBadRequest)
		return
	}

	obj, err := h.Service.GetByID(uint(id))
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Detalle no encontrado", nil)), http.StatusNotFound)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Detalle encontrado", obj))
}

// Update godoc
// @Summary     Actualizar detalle
// @Tags        RendicionDetalle
// @Accept      json
// @Produce     json
// @Param       id    path      int                   true  "ID"
// @Param       body  body      modelRendicionDetalle true  "Datos actualizados"
// @Success     200   {object}  utils.SuccessResponse
// @Failure     400   {object}  utils.ErrorResponse
// @Failure     404   {object}  utils.ErrorResponse
// @Failure     500   {object}  utils.ErrorResponse
// @Router      /gastos/rendiciones/detalle/{id} [put]
func (h *RendicionDetalleHandler) Update(w http.ResponseWriter, r *http.Request) {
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

	var obj modelRendicionDetalle
	if err := json.NewDecoder(r.Body).Decode(&obj); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "JSON inválido", nil)), http.StatusBadRequest)
		return
	}
	obj.ID = int(id)

	if err := h.Service.Update(&obj); err != nil {
		logrus.WithFields(logrus.Fields{"module": "gastos.rendicion.detalle", "func": "Update", "error": err}).Error("Error actualizando detalle")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error actualizando detalle", nil)), http.StatusInternalServerError)
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "Detalle actualizado", obj))
}

// Delete godoc
// @Summary     Eliminar detalle
// @Tags        RendicionDetalle
// @Produce     json
// @Param       id  path      int  true  "ID"
// @Success     200 {object}  utils.SuccessResponse
// @Failure     400 {object}  utils.ErrorResponse
// @Failure     404 {object}  utils.ErrorResponse
// @Failure     500 {object}  utils.ErrorResponse
// @Router      /gastos/rendiciones/detalle/{id} [delete]
func (h *RendicionDetalleHandler) Delete(w http.ResponseWriter, r *http.Request) {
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
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error eliminando detalle", nil)), http.StatusInternalServerError)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Detalle eliminado", map[string]uint{"id": uint(id)}))
}

// GetByCabeceraID godoc
// @Summary     Listar detalles por ID de cabecera
// @Tags        RendicionDetalle
// @Produce     json
// @Param       cabecera_id  path      int  true  "ID cabecera"
// @Success     200 {object}  utils.SuccessResponse
// @Failure     400 {object}  utils.ErrorResponse
// @Router      /gastos/rendiciones/{cabecera_id}/detalles [get]
func (h *RendicionDetalleHandler) GetByCabeceraID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	cidParam := chi.URLParam(r, "cabecera_id")
	cid, err := strconv.ParseUint(cidParam, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID de cabecera inválido", nil)), http.StatusBadRequest)
		return
	}

	list, err := h.Service.GetByRendicionCabeceraID(uint(cid))
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error obteniendo detalles", nil)), http.StatusInternalServerError)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Listado exitoso", list))
}

// ListByUserCreated godoc
// @Summary     Listar detalles por user_created
// @Tags        RendicionDetalle
// @Produce     json
// @Param       user_created  query     string  true  "Usuario creador (user_created)"
// @Success     200           {object}  utils.SuccessResponse
// @Failure     400           {object}  utils.ErrorResponse
// @Failure     500           {object}  utils.ErrorResponse
// @Router      /gastos/rendiciones/detalle/by-user [get]
func (h *RendicionDetalleHandler) ListByUserCreated(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	user := r.URL.Query().Get("user_created")
	if len(user) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		w.Write(utils.JSONErrorResponse(http.StatusBadRequest, "Parámetro 'user_created' es requerido", nil))
		return
	}

	list, err := h.Service.ListByUserCreated(user)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module": "gastos.rendicion.detalle",
			"func":   "ListByUserCreated",
			"user":   user,
			"error":  err,
		}).Error("Error listando detalles por user_created")

		w.WriteHeader(http.StatusInternalServerError)
		w.Write(utils.JSONErrorResponse(http.StatusInternalServerError, "Error obteniendo detalles", nil))
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "Listado exitoso", list))
}

// ListByParentTipo godoc
// @Summary Listar detalles por parent_tipo
// @Tags RendicionDetalle
// @Produce json
// @Param parent_tipo query string true "Tipo de parent (ej. informe-rendicion, conciliacion)"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /gastos/rendiciones/detalle/by-parent [get]
func (h *RendicionDetalleHandler) ListByParentTipo(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	parentTipo := r.URL.Query().Get("parent_tipo")
	if len(parentTipo) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		w.Write(utils.JSONErrorResponse(http.StatusBadRequest, "Parámetro 'parent_tipo' es requerido", nil))
		return
	}

	list, err := h.Service.ListByParentTipo(parentTipo)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module": "gastos.rendicion.detalle",
			"func":   "ListByParentTipo",
			"parent": parentTipo,
			"error":  err,
		}).Error("Error listando detalles por parent_tipo")

		w.WriteHeader(http.StatusInternalServerError)
		w.Write(utils.JSONErrorResponse(http.StatusInternalServerError, "Error obteniendo detalles", nil))
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "Listado exitoso", list))
}

// ListByUserAndParent godoc
// @Summary     Listar detalles por user_created y parent_tipo
// @Tags        RendicionDetalle
// @Produce     json
// @Param       user_created  query     string  true  "Usuario creador (user_created)"
// @Param       parent_tipo   query     string  true  "Tipo de parent (ej. informe-rendicion, conciliacion)"
// @Success     200           {object}  utils.SuccessResponse
// @Failure     400           {object}  utils.ErrorResponse
// @Failure     500           {object}  utils.ErrorResponse
// @Router      /gastos/rendiciones/detalle/by-user-parent [get]
func (h *RendicionDetalleHandler) ListByUserAndParent(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	user := r.URL.Query().Get("user_created")
	parentTipo := r.URL.Query().Get("parent_tipo")

	if len(user) == 0 || len(parentTipo) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		w.Write(utils.JSONErrorResponse(http.StatusBadRequest, "Parámetros 'user_created' y 'parent_tipo' son requeridos", nil))
		return
	}

	list, err := h.Service.ListByUserAndParent(user, parentTipo)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module": "gastos.rendicion.detalle",
			"func":   "ListByUserAndParent",
			"user":   user,
			"parent": parentTipo,
			"error":  err,
		}).Error("Error listando detalles por user+parent")

		w.WriteHeader(http.StatusInternalServerError)
		w.Write(utils.JSONErrorResponse(http.StatusInternalServerError, "Error obteniendo detalles", nil))
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "Listado exitoso", list))
}
