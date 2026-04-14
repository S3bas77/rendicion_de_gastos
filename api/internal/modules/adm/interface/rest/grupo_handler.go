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
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/sirupsen/logrus"
)

type modelGrupo = models.Grupo

type GrupoHandler struct {
	Service *usecase.GrupoService
	Config  *config.Config
}

func NewGrupoHandler(service *usecase.GrupoService, cfg *config.Config) *GrupoHandler {
	return &GrupoHandler{Service: service, Config: cfg}
}

// Create godoc
// @Summary     Crear grupo
// @Tags        Grupo
// @Accept      json
// @Produce     json
// @Param       grupo  body      modelGrupo  true  "Datos de entrada"
// @Success     201    {object}  utils.SuccessResponse
// @Failure     400    {object}  utils.ErrorResponse
// @Failure     409    {object}  utils.ErrorResponse
// @Failure     500    {object}  utils.ErrorResponse
// @Router      /admin/grupo [post]
func (h *GrupoHandler) Create(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var obj modelGrupo
	if err := json.NewDecoder(r.Body).Decode(&obj); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "JSON inválido", []utils.ErrorDetail{
			{Field: "body", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	if err := h.Service.Create(&obj); err != nil {
		// ⚠️ Duplicado → 409 Conflict
		if errors.Is(err, usecase.ErrGrupoDuplicado) {
			http.Error(w, string(utils.JSONErrorResponse(http.StatusConflict, "El grupo ya existe", []utils.ErrorDetail{
				{Field: "nombre|codigo", Message: "Ya se encuentra registrado"},
			})), http.StatusConflict)
			return
		}

		logrus.WithFields(logrus.Fields{"func": "Create", "error": err}).Error("Error creando grupo")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error creando grupo", []utils.ErrorDetail{
			{Field: "create", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write(utils.JSONResponse(http.StatusCreated, true, "Grupo creado exitosamente", obj))
}

// Listar godoc
// @Summary     Listar grupos
// @Tags        Grupo
// @Produce     json
// @Success     200  {object}  utils.SuccessResponse
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /admin/grupos [get]
func (h *GrupoHandler) Listar(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	list, err := h.Service.GetAll()
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "Listar", "error": err}).Error("Error listando grupos")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error obteniendo grupos", []utils.ErrorDetail{
			{Field: "listar", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "Listado exitoso", list))
}

// GetByID godoc
// @Summary     Obtener grupo por ID
// @Tags        Grupo
// @Produce     json
// @Param       id  path      int  true  "ID del grupo"
// @Success     200 {object}  utils.SuccessResponse
// @Failure     400 {object}  utils.ErrorResponse
// @Failure     404 {object}  utils.ErrorResponse
// @Router      /admin/grupo/{id} [get]
func (h *GrupoHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	obj, err := h.Service.GetByID(uint(id))
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "GetByID", "error": err}).Warn("Grupo no encontrado")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Grupo no encontrado", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})), http.StatusNotFound)
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "Grupo encontrado", obj))
}

// Update godoc
// @Summary     Actualizar grupo
// @Tags        Grupo
// @Accept      json
// @Produce     json
// @Param       id     path      int          true  "ID del grupo"
// @Param       grupo  body      modelGrupo   true  "Datos actualizados"
// @Success     200    {object}  utils.SuccessResponse
// @Failure     400    {object}  utils.ErrorResponse
// @Failure     404    {object}  utils.ErrorResponse
// @Failure     500    {object}  utils.ErrorResponse
// @Router      /admin/grupo/{id} [put]
func (h *GrupoHandler) Update(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	// Verificar existencia
	_, err = h.Service.GetByID(uint(id))
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Grupo no encontrado", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})), http.StatusNotFound)
		return
	}

	var obj modelGrupo
	if err := json.NewDecoder(r.Body).Decode(&obj); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "JSON inválido", []utils.ErrorDetail{
			{Field: "body", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}
	obj.ID = int(id)

	if err := h.Service.Update(&obj); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Update", "error": err}).Error("Error actualizando grupo")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error actualizando grupo", []utils.ErrorDetail{
			{Field: "update", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "Grupo actualizado correctamente", obj))
}

// Delete godoc
// @Summary     Eliminar grupo
// @Tags        Grupo
// @Produce     json
// @Param       id  path      int  true  "ID del grupo"
// @Success     200 {object}  utils.SuccessResponse
// @Failure     400 {object}  utils.ErrorResponse
// @Failure     404 {object}  utils.ErrorResponse
// @Failure     500 {object}  utils.ErrorResponse
// @Router      /admin/grupo/{id} [delete]

func (h *GrupoHandler) Delete(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	idParam := chi.URLParam(r, "id")
	id64, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}
	id := uint(id64)

	// Verificar existencia (opcional si el Service ya valida)
	if _, err := h.Service.GetByID(id); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Grupo no encontrado", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})), http.StatusNotFound)
		return
	}

	// Eliminar (usecase borra primero relaciones y luego el grupo)
	if err := h.Service.Delete(id); err != nil {
		// Configuración incompleta (por si no inyectaron GrupoRolPort)
		if errors.Is(err, usecase.ErrGrupoRolPortNil) {
			logrus.WithFields(logrus.Fields{"func": "Delete", "id": id, "error": err}).Error("Configuración incompleta")
			http.Error(w, string(utils.JSONErrorResponse(
				http.StatusInternalServerError,
				"Error del servidor: configuración incompleta",
				[]utils.ErrorDetail{{Field: "delete", Message: err.Error()}},
			)), http.StatusInternalServerError)
			return
		}

		// Mapear violación de FK (SQLSTATE 23503) → 409 Conflict
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			payload := strings.ToLower(pgErr.ConstraintName + " " + pgErr.Message + " " + pgErr.Detail)
			var friendly string
			switch {
			case strings.Contains(payload, "usuario_grupo"):
				friendly = "No se puede eliminar el grupo porque tiene usuarios asociados. Quite o reasigne los usuarios antes de eliminarlo."
			case strings.Contains(payload, "grupo_rol"):
				friendly = "No se puede eliminar el grupo porque tiene roles asociados. Quite los roles antes de eliminarlo."
			default:
				friendly = "No se puede eliminar el grupo porque tiene registros relacionados. Elimine las relaciones y vuelva a intentar."
			}

			logrus.WithFields(logrus.Fields{
				"func":            "Delete",
				"id":              id,
				"pg_code":         pgErr.Code,
				"constraint_name": pgErr.ConstraintName,
			}).Warn("Violación de FK al eliminar grupo")

			http.Error(w, string(utils.JSONErrorResponse(
				http.StatusConflict,
				friendly,
				[]utils.ErrorDetail{{Field: "delete", Message: pgErr.Message}},
			)), http.StatusConflict)
			return
		}

		// Otros errores → 500
		logrus.WithFields(logrus.Fields{"func": "Delete", "id": id, "error": err}).Error("Error eliminando grupo")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error eliminando grupo", []utils.ErrorDetail{
			{Field: "delete", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "Grupo eliminado correctamente", map[string]uint{"id": id}))
}
