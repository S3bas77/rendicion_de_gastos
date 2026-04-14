package rest

import (
	"GoTest/internal/modules/sapbusinessone/application/usecase"
	"GoTest/internal/utils"
	"net/http"

	"github.com/sirupsen/logrus"
)

type MoraHandler struct {
	MoraService *usecase.MoraService
}

func NewMoraHandler(moraService *usecase.MoraService) *MoraHandler {
	return &MoraHandler{MoraService: moraService}
}

func (h *MoraHandler) GetMora(w http.ResponseWriter, r *http.Request) {
	respo, err := h.MoraService.Mora()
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
