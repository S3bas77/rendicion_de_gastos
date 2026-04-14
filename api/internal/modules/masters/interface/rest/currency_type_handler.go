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
	"github.com/sirupsen/logrus"
)

type CurrencyTypeHandler struct {
	svc *application.CurrencyTypeService
}

func NewCurrencyTypeHandler(svc *application.CurrencyTypeService) *CurrencyTypeHandler {
	return &CurrencyTypeHandler{svc: svc}
}

// Create godoc
// @Summary     Crear moneda
// @Tags        Currency
// @Accept      json
// @Produce     json
// @Success     201   {object}  utils.SuccessResponse
// @Failure     400   {object}  utils.ErrorResponse
// @Failure     500   {object}  utils.ErrorResponse
// @Router      /masters/currency [post]
func (h *CurrencyTypeHandler) Create(w http.ResponseWriter, r *http.Request) {
	bodyBytes, _ := io.ReadAll(r.Body)
	if len(bodyBytes) == 0 {
		logrus.WithFields(logrus.Fields{"func": "Create", "error": "Empty request body"}).Error("Error creando")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", "Empty request body")
		return
	}
	r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

	var bu models.CurrencyType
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
// @Summary     Obtener moneda de servicios por ID
// @Tags        Currency
// @Produce     json
// @Param       id   path      int  true  "ID de la moneda de servicios"
// @Success     200  {object}  utils.SuccessResponse
// @Failure     400  {object}  utils.ErrorResponse
// @Failure     404  {object}  utils.ErrorResponse
// @Router      /masters/currency/{id} [get]
func (h *CurrencyTypeHandler) GetByID(w http.ResponseWriter, r *http.Request) {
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

// List godoc
// @Summary     Listar todas las moneda
// @Tags        Currency
// @Produce     json
// @Success     200  {object}  utils.SuccessResponse
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /masters/currency [get]
func (h *CurrencyTypeHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	units, err := h.svc.GetAll()
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "GetAll", "error": err.Error()}).Error("Error listando monedas")
		utils.RespondError(w, http.StatusBadRequest, "Error listando monedas", err.Error())
		return
	}
	logrus.WithFields(logrus.Fields{"func": "GetAll", "Cantidad": len(units)}).Info("Monedas obtenidas exitosamente")
	utils.RespondJSON(w, http.StatusOK, "Monedas obtenidas exitosamente", units)
}

// Update godoc
// @Summary     Actualizar moneda
// @Tags        Currency
// @Accept      json
// @Produce     json
// @Param       id    path      int  true  "ID del moneda"
// @Success     200   {object}  utils.SuccessResponse
// @Failure     400   {object}  utils.ErrorResponse
// @Failure     500   {object}  utils.ErrorResponse
// @Router      /masters/currency/{id} [put]
func (h *CurrencyTypeHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	var bu models.CurrencyType
	if err := json.NewDecoder(r.Body).Decode(&bu); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Update", "error": err.Error()}).Error("Error actualizando")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", err.Error())
		return
	}
	bu.ID = id
	if err := h.svc.Update(&bu); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Update", "error": err.Error()}).Error("Error actualizando")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", err.Error())
		return
	}
	logrus.WithFields(logrus.Fields{"func": "Update", "id": id}).Info("Actualizado correctamente")
	utils.RespondJSON(w, http.StatusOK, "Actualizado correctamente", bu)
}

func (h *CurrencyTypeHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := h.svc.Delete(id); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Delete", "error": err.Error()}).Error("Error eliminando")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", err.Error())
		return
	}
	logrus.WithFields(logrus.Fields{"func": "Delete", "id": id}).Info("Eliminado correctamente")
	utils.RespondJSON(w, http.StatusNoContent, "Eliminado correctamente", nil)
}
