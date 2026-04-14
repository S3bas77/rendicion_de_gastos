package rest

import (
	application "GoTest/internal/modules/masters/application/usecase"

	"GoTest/internal/utils"

	"net/http"

	"github.com/sirupsen/logrus"
)

type positionHandler struct {
	svc *application.PositionService
}

func NewpositionHandler(svc *application.PositionService) *positionHandler {
	return &positionHandler{svc: svc}
}

func (h *positionHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	units, err := h.svc.GetAll()
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "GetAll", "error": err.Error()}).Error("Error listando")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", err.Error())
		return
	}
	logrus.WithFields(logrus.Fields{"func": "GetAll", "Cantidad": len(units)}).Info("Lista encontrada")
	utils.RespondJSON(w, http.StatusOK, "Listado exitoso", units)
}
