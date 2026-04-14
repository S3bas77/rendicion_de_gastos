package rest

import (
	application "GoTest/internal/modules/masters/application/usecase"
	"GoTest/internal/modules/masters/domain/models"

	"GoTest/internal/utils"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/sirupsen/logrus"
)

var validate = validator.New()

type BusinessUnitHandler struct {
	svc *application.BusinessUnitService
}

func NewBusinessUnitHandler(svc *application.BusinessUnitService) *BusinessUnitHandler {
	return &BusinessUnitHandler{svc: svc}
}

// Create godoc
// @Summary     Crear unidad de negocio
// @Tags        BunisnessUnit
// @Accept      json
// @Produce     json
// @Success     201   {object}  utils.SuccessResponse
// @Failure     400   {object}  utils.ErrorResponse
// @Failure     500   {object}  utils.ErrorResponse
// @Router      /masters/business-units [post]
func (h *BusinessUnitHandler) Create(w http.ResponseWriter, r *http.Request) {
	bodyBytes, _ := io.ReadAll(r.Body)
	if len(bodyBytes) == 0 {
		logrus.WithFields(logrus.Fields{"func": "Create", "error": "Empty request body"}).Error("Error creando")
		utils.RespondError(w, http.StatusBadRequest, "Empty request body", "ERROR")
		return
	}
	r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

	var bu models.BusinessUnit
	if err := json.NewDecoder(r.Body).Decode(&bu); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Create", "error": err.Error()}).Error("Error creando")
		utils.RespondError(w, http.StatusBadRequest, err.Error(), "ERROR")
		return
	}
	if err := validate.Struct(bu); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Create", "error": err.Error()}).Error("Error creando")
		utils.RespondError(w, http.StatusBadRequest, err.Error(), "ERROR")
		return
	}
	err := h.svc.Create(&bu)
	if err.ErrorApp {
		logrus.WithFields(logrus.Fields{"func": "Create", "error": err.Message}).Error("Error creando")
		utils.RespondError(w, http.StatusBadRequest, err.Message, err.Description)
		return
	}
	logrus.WithFields(logrus.Fields{"func": "Create", "id": bu.ID}).Info("Socio de negocio creado exitosamente")
	utils.RespondJSON(w, http.StatusCreated, "Creado exitosamente", bu)
}

// GetByID godoc
// @Summary     Obtener unidad de negocio por ID
// @Tags        BunisnessUnit
// @Produce     json
// @Param       id   path      int  true  "ID del unidad de negocio"
// @Success     200  {object}  utils.SuccessResponse
// @Failure     400  {object}  utils.ErrorResponse
// @Failure     404  {object}  utils.ErrorResponse
// @Router      /masters/business-units/{id} [get]
func (h *BusinessUnitHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	bu, err := h.svc.GetByID(id)
	if err.ErrorApp {
		logrus.WithFields(logrus.Fields{"func": "GetByID", "error": err.Message}).Error("No encontrado")
		utils.RespondError(w, http.StatusBadRequest, err.Message, err.Description)
		return
	}
	logrus.WithFields(logrus.Fields{"func": "GetByID", "id": bu.ID}).Info("Encontrado")
	utils.RespondJSON(w, http.StatusOK, "Listado exitoso", bu)
}

// List godoc
// @Summary     Listar todos las unidades de negocio
// @Tags        BunisnessUnit
// @Produce     json
// @Success     200  {object}  utils.SuccessResponse
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /masters/business-units [get]
func (h *BusinessUnitHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	units, err := h.svc.GetAll()
	if err.ErrorApp {
		logrus.WithFields(logrus.Fields{"func": "GetAll", "error": err.Message}).Error("Error listando")
		utils.RespondError(w, http.StatusBadRequest, err.Message, err.Description)
		return
	}
	logrus.WithFields(logrus.Fields{"func": "GetAll", "Cantidad": len(units)}).Info("Lista encontrada")
	utils.RespondJSON(w, http.StatusOK, "Listado exitoso", units)
}

// Update godoc
// @Summary     Actualizar unidad de negocio
// @Tags        BunisnessUnit
// @Accept      json
// @Produce     json
// @Param       id    path      int  true  "ID de la unidad de negocio"
// @Success     200   {object}  utils.SuccessResponse
// @Failure     400   {object}  utils.ErrorResponse
// @Failure     500   {object}  utils.ErrorResponse
// @Router      /masters/business-units/{id} [put]
func (h *BusinessUnitHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	var bu models.BusinessUnit
	if err := json.NewDecoder(r.Body).Decode(&bu); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Update", "error": err.Error()}).Error("Error actualizando")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", err.Error())
		return
	}
	bu.ID = id
	err := h.svc.Update(&bu)
	if err.ErrorApp {
		logrus.WithFields(logrus.Fields{"func": "Update", "error": err.Message}).Error("Error actualizando")
		utils.RespondError(w, http.StatusBadRequest, err.Message, err.Description)
		return
	}
	logrus.WithFields(logrus.Fields{"func": "Update", "id": id}).Info("Actualizado correctamente")
	utils.RespondJSON(w, http.StatusOK, "Actualizado correctamente", bu)
}

// DeleteUser godoc
// @Summary     Eliminar unidad de negocio
// @Tags        BunisnessUnit
// @Produce     json
// @Param       id  path      int  true  "ID de unidad de negocio"
// @Success     200 {object}  utils.SuccessResponse
// @Failure     400 {object}  utils.ErrorResponse
// @Failure     404 {object}  utils.ErrorResponse
// @Failure     500 {object}  utils.ErrorResponse
// @Router      /admin/business-units/{id} [delete]
func (h *BusinessUnitHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	err := h.svc.Delete(id)
	if err.ErrorApp {
		logrus.WithFields(logrus.Fields{"func": "Delete", "error": err.Message}).Error("Error eliminando")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", err.Message)
		return
	}
	logrus.WithFields(logrus.Fields{"func": "Delete", "id": id}).Info("Eliminado correctamente")
	utils.RespondJSON(w, http.StatusNoContent, "Eliminado correctamente", nil)
}
