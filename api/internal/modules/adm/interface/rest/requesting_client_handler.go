package rest

import (
	"GoTest/internal/modules/adm/application/usecase"
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/utils"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/sirupsen/logrus"
)

type modelRequestingClient = models.RequestingClient

type requestingClientHandler struct {
	service *usecase.RequestingClientService
}

func NewRequestingClientHandler(service *usecase.RequestingClientService) *requestingClientHandler {
	return &requestingClientHandler{service: service}
}

// Create godoc
// @Summary     Crear cliente solicitante
// @Tags        ClienteSolicitante
// @Accept      json
// @Produce     json
// @Param       RequestingClient  body      models.RequestingClient  true  "Datos de cliente solicitante"
// @Success     201   {object}  utils.SuccessResponse
// @Failure     400   {object}  utils.ErrorResponse
// @Failure     500   {object}  utils.ErrorResponse
// @Router      /admin/requesting/client [post]
func (h *requestingClientHandler) Create(w http.ResponseWriter, r *http.Request) {
	var client modelRequestingClient
	if err := json.NewDecoder(r.Body).Decode(&client); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Create", "error": "JSON inválido"}).Error("No creado")
		utils.RespondError(w, http.StatusBadRequest, "JSON inválido", " Error al decodificar el JSON")
		return
	}

	err := h.service.Create(&client)
	if err.ErrorApp {
		logrus.WithFields(logrus.Fields{"func": "Create", "error": err.Description}).Error("No creado")
		utils.RespondError(w, http.StatusBadRequest, "Error al crear cliente solicitante", err.Description)
		return
	}

	logrus.WithFields(logrus.Fields{"func": "GetByID", "Create": client.ID}).Info("Cliente solicitante creado")
	utils.RespondJSON(w, http.StatusOK, "Cliente solicitante creado", client)
}

// GetByClientProjectID godoc
// @Summary     Obtener cliente solicitante por id cliente de proyecto
// @Tags        ClienteSolicitante
// @Produce     json
// @Param       id  path      int  true  "ID de cliente de proyecto"
// @Success     200 {object}  utils.SuccessResponse
// @Failure     400 {object}  utils.ErrorResponse
// @Failure     404 {object}  utils.ErrorResponse
// @Router      /admin/requesting/client/{id} [get]
func (h *requestingClientHandler) GetByClientProjectID(w http.ResponseWriter, r *http.Request) {
	idClient := chi.URLParam(r, "id")

	id, err := strconv.ParseUint(idClient, 10, 32)
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "GetByClientProjectID", "error": "ID inválido"}).Error("ID inválido")
		utils.RespondError(w, http.StatusBadRequest, "ID inválido", "El ID debe ser un número entero")
		return
	}

	result, err2 := h.service.GetByClientProjectID(uint(id))
	if err2.ErrorApp {
		logrus.WithFields(logrus.Fields{"func": "GetByClientProjectID", "error": err2.Message}).Error("No obtenido")
		utils.RespondError(w, http.StatusBadRequest, "Error obtener clientes solicitante", err2.Description)
		return
	}

	logrus.WithFields(logrus.Fields{"func": "GetByClientProjectID", "cantidad": len(*result)}).Info("Clientes solicitantes obtenidos")
	utils.RespondJSON(w, http.StatusOK, "Clientes solicitantes obtenidos", result)
}

// Delete godoc
// @Summary     Eliminar cliente solicitante
// @Description Elimina un cliente solicitante por su ID
// @Tags        ClienteSolicitante
// @Produce     json
// @Param       id  path      int  true  "ID cliente solicitante"
// @Success     204  {object}  utils.SuccessResponse
// @Failure     400  {object}  utils.ErrorResponse
// @Failure     404  {object}  utils.ErrorResponse
// @Router      /admin/requesting/client/{id} [delete]
func (h *requestingClientHandler) Delete(w http.ResponseWriter, r *http.Request) {

	idClient := chi.URLParam(r, "id")
	id, _ := strconv.ParseUint(idClient, 10, 32)

	erro := h.service.Delete(uint(id))
	if erro.ErrorApp {
		logrus.WithFields(logrus.Fields{"func": "Delete", "error": "Error al eliminar cliente solicitante"}).Error("Error al eliminar cliente solicitante")
		utils.RespondError(w, http.StatusBadRequest, "Error", "Error al eliminar cliente solicitante")
		return
	}
	logrus.WithFields(logrus.Fields{"func": "Delete", "ID": id}).Info("Eliminado exitoso")
	utils.RespondJSON(w, http.StatusOK, "Eliminado exitso", nil)
}
