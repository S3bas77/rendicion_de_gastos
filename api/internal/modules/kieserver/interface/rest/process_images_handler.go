package rest

import (
	"GoTest/internal/modules/kieserver/application/usecase"
	"GoTest/internal/utils"

	"net/http"

	"github.com/sirupsen/logrus"
)

type ProcessImagesHandler struct {
	ProcessImagesService *usecase.ProcessImagesService
}

func NewProcessImagesHandler(processImagesService *usecase.ProcessImagesService) *ProcessImagesHandler {
	return &ProcessImagesHandler{ProcessImagesService: processImagesService}
}
func (h *ProcessImagesHandler) GetProcessDefinitionImage(w http.ResponseWriter, r *http.Request) {
	containerId := r.Header.Get("x-containerId")
	processId := r.Header.Get("x-processInstanceId")
	apiKey := r.Header.Get("x-api-key")

	w.Header().Set("Content-Type", "application/json")
	process, err := h.ProcessImagesService.GetProcessDefinitionImage(containerId, processId, apiKey)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module": "services",
			"func":   "ObtenerTasks",
			"error":  err.Error(),
		}).Error("Error obteniendo los datos")

		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error obteniendo los datos", nil)), http.StatusInternalServerError)
		return
	}

	logrus.WithFields(logrus.Fields{
		"module":   "services",
		"func":     "startProcess",
		"cantidad": process,
	}).Info("Datos obtenidos correctamente")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Operación exitosa", process))
}
