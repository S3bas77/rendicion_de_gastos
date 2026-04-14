package rest

import (
	"GoTest/internal/modules/sapbusinessone/application/usecase"
	"GoTest/internal/utils"
	"net/http"
	"strconv"

	"github.com/sirupsen/logrus"
)

type sapHandler struct {
	service *usecase.SapService
}

func NewSapHandler(service *usecase.SapService) *sapHandler {
	return &sapHandler{service: service}
}

// VendorPaymentHandler maneja la creación de pagos a proveedores
// @Summary     Crear pago a proveedor
// @Description Envía un pago al Service Layer de SAP Business One para un proveedor específico
// @Tags        SAP
// @Produce     json
// @Param       id  query    int  true  "ID de la solicitud"
// @Success     200 {object} utils.SuccessResponse "Pago procesado exitosamente"
// @Failure     400 {object} utils.ErrorResponse "Parámetros inválidos o faltantes"
// @Failure     500 {object} utils.ErrorResponse "Error interno al procesar el pago"
// @Router      /sap/vendor-payment [post]
func (h *sapHandler) VendorPaymentHandler(w http.ResponseWriter, r *http.Request) {
	// Obtener parámetro ID desde query string
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		utils.RespondError(w, http.StatusBadRequest, "Parámetro 'id' requerido", "Falta el ID de la solicitud")
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, "ID inválido", err.Error())
		return
	}

	// Llamar al servicio SAP
	respMap, err := h.service.VendorPayment(r.Context(),uint(id))
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"func": "VendorPaymentHandler",
			"id":   id,
			"err":  err,
		}).Error("Error al procesar VendorPayment")
		utils.RespondError(w, http.StatusInternalServerError, "Error al procesar pago: "+err.Error(),"")
		return
	}

	// Responder con el map genérico obtenido de SAP
	utils.RespondJSON(w, http.StatusOK, "Pago procesado exitosamente", respMap)
}

// CancelVendorPaymentHandler maneja la anulación de pagos a proveedores
// @Summary     Anular pago a proveedor
// @Description Envia una solicitud al Service Layer de SAP Business One para anular el pago de un proveedor
// @Tags        SAP
// @Produce     json
// @Param       id  query    int  true  "ID de la solicitud"
// @Success     200 {object} utils.SuccessResponse "Pago anulado exitosamente"
// @Failure     400 {object} utils.ErrorResponse "Parámetros inválidos o faltantes"
// @Failure     500 {object} utils.ErrorResponse "Error interno al procesar la anulación"
// @Router      /sap/vendor-payment/cancel [post]
func (h *sapHandler) CancelVendorPaymentHandler(w http.ResponseWriter, r *http.Request) {
	// Obtener parámetro ID desde query string
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		utils.RespondError(w, http.StatusBadRequest, "Parámetro 'id' requerido", "Falta el ID de la solicitud")
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, "ID inválido", err.Error())
		return
	}

	// Llamar al servicio SAP para cancelar el pago
	respMap, err := h.service.CancelVendorPayment(uint(id))
	if err != nil {
		// Log de error para depuración
		logrus.WithFields(logrus.Fields{
			"func": "CancelVendorPaymentHandler",
			"id":   id,
			"err":  err,
		}).Error("Error al procesar la anulación de pago")

		// Responder con un error adecuado
		utils.RespondError(w, http.StatusInternalServerError, "Error al procesar la anulación", err.Error())
		return
	}

	// Responder con el map genérico obtenido de SAP
	utils.RespondJSON(w, http.StatusOK, "Pago anulado exitosamente", respMap)
}

// JournalEntryHandler maneja la creación de asientos contables
// @Summary     Crear asiento contable
// @Description Envía un asiento contable al Service Layer de SAP Business One a partir de una rendición
// @Tags        SAP
// @Produce     json
// @Param       id  query    int  true  "ID de la solicitud"
// @Success     200 {object} utils.SuccessResponse "Asiento contable procesado exitosamente"
// @Failure     400 {object} utils.ErrorResponse "Parámetros inválidos o faltantes"
// @Failure     500 {object} utils.ErrorResponse "Error interno al procesar el asiento"
// @Router      /sap/journal-entry [post]
func (h *sapHandler) JournalEntryHandler(w http.ResponseWriter, r *http.Request) {
	// Obtener parámetro ID
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		utils.RespondError(w, http.StatusBadRequest, "Parámetro 'id' requerido", "Falta el ID de la solicitud")
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, "ID inválido", err.Error())
		return
	}

	// Llamar al servicio SAP (JournalEntry)
	respMap, err := h.service.JournalEntry(r.Context(), uint(id))
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"func": "JournalEntryHandler",
			"id":   id,
			"err":  err,
		}).Error("Error al procesar JournalEntry")
		utils.RespondError(w, http.StatusInternalServerError, "Error al procesar asiento contable: "+err.Error(), err.Error())
		return
	}

	//  Responder con el resultado
	utils.RespondJSON(w, http.StatusOK, "Asiento contable procesado exitosamente", respMap)
}
