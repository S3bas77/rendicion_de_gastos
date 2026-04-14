// internal/modules/masters/interface/rest/reference_centers_handler.go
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

type ReferenceCentersHandler struct {
	svc *application.ReferenceCentersService
}

func NewReferenceCentersHandler(svc *application.ReferenceCentersService) *ReferenceCentersHandler {
	return &ReferenceCentersHandler{svc: svc}
}

// ListReferenceCenters godoc
// @Summary     Listar centros de referencia
// @Tags        ReferenceCenter
// @Produce     json
// @Success     200 {object}  utils.SuccessResponse
// @Failure     500 {object}  utils.ErrorResponse
// @Router      /masters/reference-centers [get]
func (h *ReferenceCentersHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	centers, err := h.svc.GetAll()
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "GetAll", "error": err.Error()}).Error("Error listando")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", err.Error())
		return
	}
	logrus.WithFields(logrus.Fields{"func": "GetAll", "Cantidad": len(centers)}).Info("Lista encontrada")
	utils.RespondJSON(w, http.StatusOK, "Listado exitoso", centers)
}

// CreateReferenceCenter godoc
// @Summary     Crear centro de referencia
// @Tags        ReferenceCenter
// @Accept      json
// @Produce     json
// @Param       reference_center  body      models.ReferenceCenter  true  "Datos del centro"
// @Success     201               {object}  utils.SuccessResponse
// @Failure     400               {object}  utils.ErrorResponse
// @Failure     500               {object}  utils.ErrorResponse
// @Router      /masters/reference-centers [post]
func (h *ReferenceCentersHandler) Create(w http.ResponseWriter, r *http.Request) {
	bodyBytes, _ := io.ReadAll(r.Body)
	if len(bodyBytes) == 0 {
		logrus.WithFields(logrus.Fields{"func": "Create", "error": "Empty request body"}).Error("Error creando")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", "Empty request body")
		return
	}
	r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

	var rc models.ReferenceCenter
	if err := json.NewDecoder(r.Body).Decode(&rc); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Create", "error": err.Error()}).Error("Error creando")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", err.Error())
		return
	}
	if err := validate.Struct(rc); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Create", "error": err.Error()}).Error("Error creando")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", err.Error())
		return
	}
	if err := h.svc.Create(&rc); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Create", "error": err.Error()}).Error("Error creando")
		utils.RespondError(w, http.StatusInternalServerError, "ERROR", err.Error())
		return
	}
	logrus.WithFields(logrus.Fields{"func": "Create", "id": rc.ID}).Info("Centro creado exitosamente")
	utils.RespondJSON(w, http.StatusCreated, "Creado exitosamente", rc)
}

// GetReferenceCenterByID godoc
// @Summary     Obtener centro por ID
// @Tags        ReferenceCenter
// @Produce     json
// @Param       id  path      int  true  "ID del centro"
// @Success     200 {object}  utils.SuccessResponse
// @Failure     400 {object}  utils.ErrorResponse
// @Failure     404 {object}  utils.ErrorResponse
// @Router      /masters/reference-centers/{id} [get]
func (h *ReferenceCentersHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	rc, err := h.svc.GetByID(id)
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "GetByID", "error": err.Error()}).Error("No encontrado")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", err.Error())
		return
	}
	logrus.WithFields(logrus.Fields{"func": "GetByID", "id": rc.ID}).Info("Encontrado")
	utils.RespondJSON(w, http.StatusOK, "Encontrado", rc)
}

// UpdateReferenceCenter godoc
// @Summary     Actualizar centro
// @Tags        ReferenceCenter
// @Accept      json
// @Produce     json
// @Param       id                path      int                   true  "ID del centro"
// @Param       reference_center  body      models.ReferenceCenter  true  "Datos a actualizar"
// @Success     200               {object}  utils.SuccessResponse
// @Failure     400               {object}  utils.ErrorResponse
// @Failure     500               {object}  utils.ErrorResponse
// @Router      /masters/reference-centers/{id} [put]
func (h *ReferenceCentersHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	var rc models.ReferenceCenter
	if err := json.NewDecoder(r.Body).Decode(&rc); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Update", "error": err.Error()}).Error("Error actualizando")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", err.Error())
		return
	}
	rc.ID = id
	if err := h.svc.Update(&rc); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Update", "error": err.Error()}).Error("Error actualizando")
		utils.RespondError(w, http.StatusInternalServerError, "ERROR", err.Error())
		return
	}
	logrus.WithFields(logrus.Fields{"func": "Update", "id": id}).Info("Actualizado correctamente")
	utils.RespondJSON(w, http.StatusOK, "Actualizado correctamente", rc)
}

// DeleteReferenceCenter godoc
// @Summary     Eliminar centro
// @Tags        ReferenceCenter
// @Produce     json
// @Param       id  path      int  true  "ID del centro"
// @Success     204 {object}  utils.SuccessResponse
// @Failure     400 {object}  utils.ErrorResponse
// @Failure     500 {object}  utils.ErrorResponse
// @Router      /masters/reference-centers/{id} [delete]
func (h *ReferenceCentersHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := h.svc.Delete(id); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Delete", "error": err.Error()}).Error("Error eliminando")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", err.Error())
		return
	}
	logrus.WithFields(logrus.Fields{"func": "Delete", "id": id}).Info("Eliminado correctamente")
	utils.RespondJSON(w, http.StatusNoContent, "Eliminado correctamente", nil)
}
