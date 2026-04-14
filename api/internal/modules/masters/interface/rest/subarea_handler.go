package rest

import (
	application "GoTest/internal/modules/masters/application/usecase"
	dto "GoTest/internal/modules/masters/domain/dto"

	"GoTest/internal/utils"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/sirupsen/logrus"
)

type SubareaHandler struct {
	svc *application.SubareaService
}

func NewSubareaHandler(svc *application.SubareaService) *SubareaHandler {
	return &SubareaHandler{svc: svc}
}

// Create godoc
// @Summary     Crear subárea
// @Description Crea una subárea en el sistema.
// @Tags        Subareas
// @Accept      json
// @Produce     json
// @Param       data  body      dto.SubareaDTO  true  "Datos de subárea"
// @Success     201   {object}  utils.SuccessResponse
// @Failure     400   {object}  utils.ErrorResponse
// @Failure     500   {object}  utils.ErrorResponse
// @Router      /masters/subareas [post]
func (h *SubareaHandler) Create(w http.ResponseWriter, r *http.Request) {
	bodyBytes, _ := io.ReadAll(r.Body)
	if len(bodyBytes) == 0 {
		logrus.WithFields(logrus.Fields{"func": "Create", "error": "Empty request body"}).Error("Error creando")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", "Empty request body")
		return
	}
	r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

	var bu dto.SubareaDTO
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
		utils.RespondError(w, http.StatusBadRequest, "ERROR", err.Error())
		return
	}
	logrus.WithFields(logrus.Fields{"func": "Create", "id": bu.ID}).Info("Subarea creado exitosamente")
	utils.RespondJSON(w, http.StatusCreated, "Creado exitosamente", bu)
}

// GetByID godoc
// @Summary     Obtener subárea por ID
// @Description Obtiene una subárea por su ID.
// @Tags        Subareas
// @Accept      json
// @Produce     json
// @Param       id   path      int  true  "ID de la subárea"
// @Success     200  {object}  utils.SuccessResponse
// @Failure     400  {object}  utils.ErrorResponse
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /masters/subareas/{id} [get]
func (h *SubareaHandler) GetByID(w http.ResponseWriter, r *http.Request) {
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

// GetAll godoc
// @Summary     Listar todas las subáreas
// @Description Obtiene una lista de todas las subáreas.
// @Tags        Subareas
// @Accept      json
// @Produce     json
// @Success     200  {object}  utils.SuccessResponse
// @Failure     400  {object}  utils.ErrorResponse
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /masters/subareas [get]
func (h *SubareaHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	units, err := h.svc.GetAll()
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "GetAll", "error": err.Error()}).Error("Error listando")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", err.Error())
		return
	}
	logrus.WithFields(logrus.Fields{"func": "GetAll", "Cantidad": len(units)}).Info("Lista encontrada")
	utils.RespondJSON(w, http.StatusOK, "Listado exitoso", units)
}

// Update godoc
// @Summary     Actualizar subárea
// @Description Actualiza una subárea existente.
// @Tags        Subareas
// @Accept      json
// @Produce     json
// @Param       id    path      int                true  "ID de la subárea"
// @Param       data  body      dto.SubareaDTO  true  "Datos de subárea"
// @Success     200   {object}  utils.SuccessResponse
// @Failure     400   {object}  utils.ErrorResponse
// @Failure     500   {object}  utils.ErrorResponse
// @Router      /masters/subareas [put]
func (h *SubareaHandler) Update(w http.ResponseWriter, r *http.Request) {

	var bu []dto.SubareaDTO
	if err := json.NewDecoder(r.Body).Decode(&bu); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Update", "error": err.Error()}).Error("Error actualizando")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", err.Error())
		return
	}

	if err := h.svc.Update(r.Context(), &bu); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Update", "error": err.Error()}).Error("Error actualizando")
		utils.RespondError(w, http.StatusBadRequest, err.Error(), "")
		return
	}
	logrus.WithFields(logrus.Fields{"func": "Update", "id": 0}).Info("Actualizado correctamente")
	utils.RespondJSON(w, http.StatusOK, "Actualizado correctamente", bu)
}

// Delete godoc
// @Summary     Eliminar subárea
// @Description Elimina una subárea por su ID.
// @Tags        Subareas
// @Accept      json
// @Produce     json
// @Param       id   path      int  true  "ID de la subárea"
// @Success     204  {object}  utils.SuccessResponse
// @Failure     400  {object}  utils.ErrorResponse
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /masters/subareas/{id} [delete]
func (h *SubareaHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := h.svc.Delete(id); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Delete", "error": err.Error()}).Error("Error eliminando")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", err.Error())
		return
	}
	logrus.WithFields(logrus.Fields{"func": "Delete", "id": id}).Info("Eliminado correctamente")
	utils.RespondJSON(w, http.StatusNoContent, "Eliminado correctamente", nil)
}
