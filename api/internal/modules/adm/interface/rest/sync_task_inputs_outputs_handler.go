package rest

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/adm/application/usecase"
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/utils"
	"encoding/json"
	"net/http"

	"github.com/sirupsen/logrus"
)

type SyncTaskInputsOutputsHandler struct {
	SyncService *usecase.SyncInputsOutputsTaskService
	Config      *config.Config
}

func NewSyncTaskInputsOutputsHandler(service *usecase.SyncInputsOutputsTaskService, cfg *config.Config) *SyncTaskInputsOutputsHandler {
	return &SyncTaskInputsOutputsHandler{SyncService: service, Config: cfg}
}

func (h *SyncTaskInputsOutputsHandler) GetAllInputsOutputs(w http.ResponseWriter, r *http.Request) {
	containerId := r.Header.Get("x-containerId")
	processId := r.Header.Get("x-processId")
	apiKey := r.Header.Get("x-api-key")
	variables, err := h.SyncService.GetAllInputsOutputs(containerId, processId, h.Config, apiKey)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module": "services",
			"func":   "GetAllInputsOutputs",
			"error":  err.Error(),
		}).Error("Error obteniendo las variables")

		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error obteniendo las variables", nil)), http.StatusInternalServerError)
		return
	}
	logrus.WithFields(logrus.Fields{
		"module":   "services",
		"func":     "GetAllInputsOutputs",
		"cantidad": len(variables),
	}).Info("Variables obtenidas correctamente")

	w.Header().Set("Content-Type", "application/json")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Operación exitosa", variables))

}
func (h *SyncTaskInputsOutputsHandler) GetInputsOutputsByProcessId(w http.ResponseWriter, r *http.Request) {

	taskName := r.Header.Get("x-taskName")
	processId := r.Header.Get("x-processId")
	variables, err := h.SyncService.GetInputsOutputsByProcessId(taskName, processId)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module": "services",
			"func":   "GetAllVariables",
			"error":  err.Error(),
		}).Error("Error obteniendo las variables")

		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error obteniendo las variables", nil)), http.StatusInternalServerError)
		return
	}
	logrus.WithFields(logrus.Fields{
		"module":   "services",
		"func":     "GetInputsOutputsByProcessId",
		"cantidad": len(variables),
	}).Info("Variables obteniendo correctamente")
	w.Header().Set("Content-Type", "application/json")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Operación exitosa", variables))

}

func (h *SyncTaskInputsOutputsHandler) UpdateInputsOutputs(w http.ResponseWriter, r *http.Request) {
	var variables models.TaskInputsOutputs
	errBody := json.NewDecoder(r.Body).Decode(&variables)
	if errBody != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Request body no válido", nil)), http.StatusInternalServerError)
		return
	}
	err := h.SyncService.UpdateInputsOutputsTask(&variables)

	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module": "services",
			"func":   "GetAllVariables",
			"error":  err.Error(),
		}).Error("Error actualizando las variables")

		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error obteniendo las variables", nil)), http.StatusInternalServerError)
		return
	}

	logrus.WithFields(logrus.Fields{
		"module":   "services",
		"func":     "GetAllVaUpdateInputsOutputsriables",
		"cantidad": "",
	}).Info("Variables actualizadas correctamente")

	w.Header().Set("Content-Type", "application/json")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Operación exitosa", ""))

}
