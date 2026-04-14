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

type PracticalAreaHandler struct {
	svc *application.PracticalAreaService
}

func NewPracticalAreaHandler(svc *application.PracticalAreaService) *PracticalAreaHandler {
	return &PracticalAreaHandler{svc: svc}
}

// Create godoc
// @Summary     Crear área práctica
// @Description Crea un área práctica en el sistema.
// @Tags        PracticalAreas
// @Accept      json
// @Produce     json
// @Param       data  body      dto.PracticalAreaDTO  true  "Datos de área práctica"
// @Success     201   {object}  utils.SuccessResponse
// @Failure     400   {object}  utils.ErrorResponse
// @Failure     500   {object}  utils.ErrorResponse
// @Router      /masters/practical-areas [post]
func (h *PracticalAreaHandler) Create(w http.ResponseWriter, r *http.Request) {
	bodyBytes, _ := io.ReadAll(r.Body)
	if len(bodyBytes) == 0 {
		logrus.WithFields(logrus.Fields{"func": "Create", "error": "Empty request body"}).Error("Error creando")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", "Empty request body")
		return
	}
	r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

	var bu dto.PracticalAreaDTO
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
	logrus.WithFields(logrus.Fields{"func": "Create", "id": bu.ID}).Info("Socio de negocio creado exitosamente")
	utils.RespondJSON(w, http.StatusCreated, "Creado exitosamente", bu)
}

// GetByID godoc
// @Summary     Obtener área práctica por ID
// @Description Obtiene un área práctica por su ID.
// @Tags        PractaicalAreas
// @Accept      json
// @Produce     json
// @Param       id   path      int  true  "ID del área práctica"
// @Success     200  {object}  utils.SuccessResponse
// @Failure     400  {object}  utils.ErrorResponse
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /masters/practical-areas/{id} [get]
func (h *PracticalAreaHandler) GetByID(w http.ResponseWriter, r *http.Request) {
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
// @Summary     Listar todas las áreas prácticas
// @Description Obtiene una lista de todas las áreas prácticas.
// @Tags        PractaicalAreas
// @Accept      json
// @Produce     json
// @Success     200  {object}  utils.SuccessResponse
// @Failure     400  {object}  utils.ErrorResponse
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /masters/practical-areas [get]
func (h *PracticalAreaHandler) GetAll(w http.ResponseWriter, r *http.Request) {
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
// @Summary     Actualizar área práctica
// @Description Actualiza un área práctica existente.
// @Tags        PractaicalAreas
// @Accept      json
// @Produce     json
// @Param       id    path      int                true  "ID del área práctica"
// @Param       data  body      models.PracticalArea  true  "Datos de área práctica"
// @Success     200   {object}  utils.SuccessResponse
// @Failure     400   {object}  utils.ErrorResponse
// @Failure     500   {object}  utils.ErrorResponse
// @Router      /masters/practical-areas/{id} [put]
func (h *PracticalAreaHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	var bu dto.PracticalAreaDTO
	if err := json.NewDecoder(r.Body).Decode(&bu); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Update", "error": err.Error()}).Error("Error actualizando")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", err.Error())
		return
	}
	bu.ID = id
	if err := h.svc.Update(r.Context(), &bu); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Update", "error": err.Error()}).Error("Error actualizando")
		utils.RespondError(w, http.StatusBadRequest, err.Error(), "")
		return
	}
	logrus.WithFields(logrus.Fields{"func": "Update", "id": id}).Info("Actualizado correctamente")
	utils.RespondJSON(w, http.StatusOK, "Actualizado correctamente", bu)
}

// Delete godoc
// @Summary     Eliminar área práctica
// @Description Elimina un área práctica por su ID.
// @Tags        PractaicalAreas
// @Accept      json
// @Produce     json
// @Param       id   path      int  true  "ID del área práctica"
// @Success     204  {object}  utils.SuccessResponse
// @Failure     400  {object}  utils.ErrorResponse
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /masters/practical-areas/{id} [delete]
func (h *PracticalAreaHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := h.svc.Delete(id); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Delete", "error": err.Error()}).Error("Error eliminando")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", err.Error())
		return
	}
	logrus.WithFields(logrus.Fields{"func": "Delete", "id": id}).Info("Eliminado correctamente")
	utils.RespondJSON(w, http.StatusNoContent, "Eliminado correctamente", nil)
}
