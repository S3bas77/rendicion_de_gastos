package rest

import (
	application "GoTest/internal/modules/masters/application/usecase"
	models "GoTest/internal/modules/masters/domain/models"

	"GoTest/internal/utils"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/sirupsen/logrus"
)

type RegionalesHandler struct {
	svc *application.RegionalesServices
}

func NewRegionalesHandler(svc *application.RegionalesServices) *RegionalesHandler {
	return &RegionalesHandler{svc: svc}
}

// ListRegionals godoc
// @Summary     Listar regionales
// @Tags        Regional
// @Produce     json
// @Success     200 {object}  utils.SuccessResponse
// @Failure     500 {object}  utils.ErrorResponse
// @Router      /masters/regionales [get]
func (h *RegionalesHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	units, err := h.svc.GetAll()
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "GetAll", "error": err.Error()}).Error("Error listando")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", err.Error())
		return
	}
	logrus.WithFields(logrus.Fields{"func": "GetAll", "Cantidad": len(units)}).Info("Lista encontrada")
	utils.RespondJSON(w, http.StatusOK, "Listado exitoso", units)
}

// CreateRegional godoc
// @Summary     Crear Regional
// @Tags        Regional
// @Accept      json
// @Produce     json
// @Param       regional  body      models.Regional  true  "Datos de la regional"
// @Success     201       {object}  utils.SuccessResponse
// @Failure     400       {object}  utils.ErrorResponse
// @Failure     500       {object}  utils.ErrorResponse
// @Router      /masters/regional [post]
func (h *RegionalesHandler) Create(w http.ResponseWriter, r *http.Request) {
	bodyBytes, _ := io.ReadAll(r.Body)
	if len(bodyBytes) == 0 {
		logrus.WithFields(logrus.Fields{"func": "Create", "error": "Empty request body"}).Error("Error creando")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", "Empty request body")
		return
	}
	r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

	var bu models.Regional
	if err := json.NewDecoder(r.Body).Decode(&bu); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Create", "error": err.Error()}).Error("Error creando")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", err.Error())
		return
	}
	if err := validate.Struct(bu); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Create", "error": err.Error()}).Error("Error creando")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", err.Error())
		return
	}
	if err := h.svc.Create(&bu); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Create", "error": err.Error()}).Error("Error creando")
		utils.RespondError(w, http.StatusInternalServerError, "ERROR", err.Error())
		return
	}
	logrus.WithFields(logrus.Fields{"func": "Create", "id": bu.ID}).Info("Regional creada exitosamente")
	utils.RespondJSON(w, http.StatusCreated, "Creado exitosamente", bu)
}

// GetRegionalByID godoc
// @Summary     Obtener regional por ID
// @Tags        Regional
// @Produce     json
// @Param       id  path      int  true  "ID de la regional"
// @Success     200 {object}  utils.SuccessResponse
// @Failure     400 {object}  utils.ErrorResponse
// @Failure     404 {object}  utils.ErrorResponse
// @Router      /masters/regional/{id} [get]
func (h *RegionalesHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	bu, err := h.svc.GetByID(id)
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "GetByID", "error": err.Error()}).Error("No encontrado")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", err.Error())
		return
	}
	logrus.WithFields(logrus.Fields{"func": "GetByID", "id": bu.ID}).Info("Encontrado")
	utils.RespondJSON(w, http.StatusOK, "Encontrado", bu)
}

// UpdateRegional godoc
// @Summary     Actualizar regional
// @Tags        Regional
// @Accept      json
// @Produce     json
// @Param       id        path      int              true  "ID de la regional"
// @Param       regional  body      models.Regional  true  "Datos a actualizar"
// @Success     200       {object}  utils.SuccessResponse
// @Failure     400       {object}  utils.ErrorResponse
// @Failure     500       {object}  utils.ErrorResponse
// @Router      /masters/regional/{id} [put]
func (h *RegionalesHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	var bu models.Regional
	if err := json.NewDecoder(r.Body).Decode(&bu); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Update", "error": err.Error()}).Error("Error actualizando")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", err.Error())
		return
	}
	bu.ID = id
	if err := h.svc.Update(&bu); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Update", "error": err.Error()}).Error("Error actualizando")
		utils.RespondError(w, http.StatusInternalServerError, "ERROR", err.Error())
		return
	}
	logrus.WithFields(logrus.Fields{"func": "Update", "id": id}).Info("Actualizado correctamente")
	utils.RespondJSON(w, http.StatusOK, "Actualizado correctamente", bu)
}

// DeleteRegional godoc
// @Summary     Eliminar regional
// @Tags        Regional
// @Produce     json
// @Param       id  path      int  true  "ID de la regional"
// @Success     204 {object}  utils.SuccessResponse
// @Failure     400 {object}  utils.ErrorResponse
// @Failure     500 {object}  utils.ErrorResponse
// @Router      /masters/regional/{id} [delete]
func (h *RegionalesHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := h.svc.Delete(id); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Delete", "error": err.Error()}).Error("Error eliminando")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", err.Error())
		return
	}
	logrus.WithFields(logrus.Fields{"func": "Delete", "id": id}).Info("Eliminado correctamente")
	utils.RespondJSON(w, http.StatusNoContent, "Eliminado correctamente", nil)
}
