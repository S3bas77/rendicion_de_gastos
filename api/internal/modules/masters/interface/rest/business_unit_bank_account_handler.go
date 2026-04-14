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
	_ "github.com/go-playground/validator/v10"
	"github.com/sirupsen/logrus"
)

//var validate = validator.New()

type BankAccountHandler struct {
	svc *application.BankAccountService
}

func NewBankAccountHandler(svc *application.BankAccountService) *BankAccountHandler {
	return &BankAccountHandler{svc: svc}
}

// Create godoc
// @Summary     Crear cuenta bancaria
// @Tags        BankAccount
// @Accept      json
// @Produce     json
// @Success     201   {object}  utils.SuccessResponse
// @Failure     400   {object}  utils.ErrorResponse
// @Failure     500   {object}  utils.ErrorResponse
// @Router      /masters/bank-accounts [post]
func (h *BankAccountHandler) Create(w http.ResponseWriter, r *http.Request) {
	// Leer el cuerpo de la solicitud
	bodyBytes, _ := io.ReadAll(r.Body)
	if len(bodyBytes) == 0 {
		logrus.WithFields(logrus.Fields{"func": "Create", "error": "Empty request body"}).Error("Error creando cuenta bancaria")
		utils.RespondError(w, http.StatusBadRequest, "Cuerpo de solicitud vacío", "ERROR")
		return
	}
	r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

	// Decodificar el cuerpo JSON
	var ba models.BusinessUnitBankAccount
	if err := json.NewDecoder(r.Body).Decode(&ba); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Create", "error": err.Error()}).Error("Error creando cuenta bancaria")
		utils.RespondError(w, http.StatusBadRequest, err.Error(), "ERROR")
		return
	}

	// Validar el modelo usando la librería de validación
	if err := validate.Struct(ba); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Create", "error": err.Error()}).Error("Error creando cuenta bancaria")
		utils.RespondError(w, http.StatusBadRequest, err.Error(), "ERROR")
		return
	}

	// Crear la cuenta bancaria
	err := h.svc.Create(&ba)
	if err.ErrorApp {
		logrus.WithFields(logrus.Fields{"func": "Create", "error": err.Message}).Error("Error creando cuenta bancaria")
		utils.RespondError(w, http.StatusBadRequest, err.Message, err.Description)
		return
	}

	logrus.WithFields(logrus.Fields{"func": "Create", "id": ba.ID}).Info("Cuenta bancaria creada exitosamente")
	utils.RespondJSON(w, http.StatusCreated, "Creado exitosamente", ba)
}

// GetByID godoc
// @Summary     Obtener cuenta bancaria por ID
// @Tags        BankAccount
// @Produce     json
// @Param       id   path      int  true  "ID de la cuenta bancaria"
// @Success     200  {object}  utils.SuccessResponse
// @Failure     400  {object}  utils.ErrorResponse
// @Failure     404  {object}  utils.ErrorResponse
// @Router      /masters/bank-accounts/{id} [get]
func (h *BankAccountHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, "ID inválido", "ERROR")
		return
	}

	// Obtener la cuenta bancaria por ID
	//utils.Errors:= h.svc.GetByID(id)
	ba, erro := h.svc.GetByID(id)
	if erro.ErrorApp {
		logrus.WithFields(logrus.Fields{"func": "GetByID", "error": erro.Message}).Error("No encontrado")
		utils.RespondError(w, http.StatusBadRequest, erro.Message, erro.Description)
		return
	}

	logrus.WithFields(logrus.Fields{"func": "GetByID", "id": ba.ID}).Info("Cuenta bancaria encontrada")
	utils.RespondJSON(w, http.StatusOK, "Listado exitoso", ba)
}

// GetAll godoc
// @Summary     Listar todas las cuentas bancarias
// @Tags        BankAccount
// @Produce     json
// @Success     200  {object}  utils.SuccessResponse
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /masters/bank-accounts [get]
func (h *BankAccountHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	// Listar todas las cuentas bancarias
	bankAccounts, err := h.svc.GetAll()
	if err.ErrorApp {
		logrus.WithFields(logrus.Fields{"func": "GetAll", "error": err.Message}).Error("Error listando cuentas bancarias")
		utils.RespondError(w, http.StatusBadRequest, err.Message, err.Description)
		return
	}

	logrus.WithFields(logrus.Fields{"func": "GetAll", "cantidad": len(bankAccounts)}).Info("Cuentas bancarias listadas exitosamente")
	utils.RespondJSON(w, http.StatusOK, "Listado exitoso", bankAccounts)
}

// Update godoc
// @Summary     Actualizar cuenta bancaria
// @Tags        BankAccount
// @Accept      json
// @Produce     json
// @Param       id    path      int                true  "ID de la cuenta bancaria"
// @Success     200   {object}  utils.SuccessResponse
// @Failure     400   {object}  utils.ErrorResponse
// @Failure     500   {object}  utils.ErrorResponse
// @Router      /masters/bank-accounts/{id} [put]
func (h *BankAccountHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	var ba models.BusinessUnitBankAccount
	if err := json.NewDecoder(r.Body).Decode(&ba); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Error en la solicitud", err.Error())
		return
	}

	ba.ID = id
	// Actualizar la cuenta bancaria
	err := h.svc.Update(&ba)
	if err.ErrorApp {
		logrus.WithFields(logrus.Fields{"func": "Update", "error": err.Message}).Error("Error actualizando cuenta bancaria")
		utils.RespondError(w, http.StatusBadRequest, err.Message, err.Description)
		return
	}

	logrus.WithFields(logrus.Fields{"func": "Update", "id": id}).Info("Cuenta bancaria actualizada exitosamente")
	utils.RespondJSON(w, http.StatusOK, "Actualizado exitosamente", ba)
}

// Delete godoc
// @Summary     Eliminar cuenta bancaria
// @Tags        BankAccount
// @Produce     json
// @Param       id  path      int  true  "ID de la cuenta bancaria"
// @Success     200 {object}  utils.SuccessResponse
// @Failure     400 {object}  utils.ErrorResponse
// @Failure     500 {object}  utils.ErrorResponse
// @Router      /masters/bank-accounts/{id} [delete]
func (h *BankAccountHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	err := h.svc.Delete(id)
	if err.ErrorApp {
		utils.RespondError(w, http.StatusBadRequest, "Error al eliminar", err.Message)
		return
	}

	logrus.WithFields(logrus.Fields{"func": "Delete", "id": id}).Info("Cuenta bancaria eliminada correctamente")
	utils.RespondJSON(w, http.StatusNoContent, "Eliminado correctamente", nil)
}
