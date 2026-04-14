package rest

import (
	"GoTest/internal/modules/sapbusinessone/application/usecase"
	"GoTest/internal/utils"
	"net/http"

	"github.com/sirupsen/logrus"
)

type ClientHandler struct {
	service *usecase.ClienteService
}

func NewClientHandler(moraService *usecase.ClienteService) *ClientHandler {
	return &ClientHandler{service: moraService}
}

func (h *ClientHandler) GetCliente(w http.ResponseWriter, r *http.Request) {
	respo, err := h.service.Cliente()
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module": "services",
			"func":   "StartProcess",
			"error":  err.Error(),
		}).Error("Error obteniendo los datos")

		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error obteniendo los datos", nil)), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Operación exitosa", respo))
}
