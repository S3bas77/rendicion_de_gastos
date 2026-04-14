package rest

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/adm/application/usecase"
	"GoTest/internal/utils"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/sirupsen/logrus"
)

type RequestEmailHandler struct {
	Service *usecase.RequestEmailService
	Config  *config.Config
}

func NewRequestEmailHandler(service *usecase.RequestEmailService, cfg *config.Config) *RequestEmailHandler {
	return &RequestEmailHandler{Service: service, Config: cfg}
}

// SendTaskNotification godoc
// @Summary     Enviar notificación de tarea por correo
// @Tags        Correo
// @Produce     json
// @Param       idSolicitud  path      int     true  "ID de la solicitud"
// @Param       tipo         path      string  true  "Tipo de tarea"
// @Param       message      path      string  true  "Mensaje de la notificación"
// @Success     200          {object}  utils.SuccessResponse
// @Failure     400          {object}  utils.ErrorResponse
// @Failure     500          {object}  utils.ErrorResponse
// @Router      /admin/send-task-email/{idSolicitud}/{tipo}/{message} [get]
func (h *RequestEmailHandler) SendTaskNotification(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Obtener parámetros de la URL
	idSolicitudParam := chi.URLParam(r, "idSolicitud")
	tipo := chi.URLParam(r, "tipo")
	message := chi.URLParam(r, "message")

	// Convertir idSolicitud a uint
	idSolicitud, err := strconv.ParseUint(idSolicitudParam, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID de solicitud inválido", []utils.ErrorDetail{
			{Field: "idSolicitud", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	// Llamar al servicio para enviar el correo
	err = h.Service.SendTaskNotificationEmail(uint(idSolicitud), tipo, message)
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "SendTaskNotification", "error": err}).Error("Error enviando correo de tarea")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error enviando correo de tarea", []utils.ErrorDetail{
			{Field: "send-email", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}

	// Responder con éxito
	w.WriteHeader(http.StatusOK)
	w.Write(utils.JSONResponse(http.StatusOK, true, "Correo enviado correctamente", nil))
}

// SendExpirationNotification godoc
// @Summary     Enviar notificación de vencimiento de solicitud por correo
// @Tags        Correo
// @Produce     json
// @Param       daysBefore  query     int     true  "Días antes del vencimiento para enviar la notificación"
// @Success     200         {object}  utils.SuccessResponse
// @Failure     400         {object}  utils.ErrorResponse
// @Failure     500         {object}  utils.ErrorResponse
// @Router      /admin/send-expiration-notification [get]
func (h *RequestEmailHandler) SendExpirationNotification(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Llamar al servicio para enviar la notificación de vencimiento
	err := h.Service.SendExpirationNotificationEmail()
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "SendExpirationNotification", "error": err}).Error("Error enviando notificación de vencimiento")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error enviando notificación de vencimiento", []utils.ErrorDetail{
			{Field: "send-notification", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}

	// Responder con éxito
	w.WriteHeader(http.StatusOK)
}
