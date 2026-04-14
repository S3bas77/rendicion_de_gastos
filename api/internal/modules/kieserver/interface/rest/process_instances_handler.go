package rest

import (
	"GoTest/internal/modules/kieserver/application/usecase"
	"GoTest/internal/utils"
	"encoding/json"
	"strconv"

	"net/http"

	"github.com/sirupsen/logrus"
)

type ProcessInstancesHandler struct {
	ProcessInstancesService *usecase.ProcessInstancesService
}

func NewProcessInstancesHandler(processInstancesService *usecase.ProcessInstancesService) *ProcessInstancesHandler {
	return &ProcessInstancesHandler{ProcessInstancesService: processInstancesService}
}

func (h *ProcessInstancesHandler) StartProcess(w http.ResponseWriter, r *http.Request) {
	containerId := r.Header.Get("x-containerId")
	processId := r.Header.Get("x-processId")
	apiKey := r.Header.Get("x-api-key")

	var variables map[string]interface{}

	// 1️⃣ Leer el body JSON que envió el frontend
	err := json.NewDecoder(r.Body).Decode(&variables)
	if err != nil {
		http.Error(w, "Body inválido", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	process, err := h.ProcessInstancesService.StartProcess(containerId, processId, variables, apiKey)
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
func (h *ProcessInstancesHandler) StartProcessWithCorrelation(w http.ResponseWriter, r *http.Request) {
	containerId := r.Header.Get("x-containerId")
	processId := r.Header.Get("x-processId")
	correlationKey := r.Header.Get("x-correlationKey")
	apiKey := r.Header.Get("x-userkie")

	var variables map[string]interface{}

	// 1️⃣ Leer el body JSON que envió el frontend
	err := json.NewDecoder(r.Body).Decode(&variables)
	if err != nil {
		http.Error(w, "Body inválido", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	process, errs := h.ProcessInstancesService.StartProcessWithCorrelation(containerId, processId, correlationKey, variables, apiKey)
	if errs.Type == "external" {
		logrus.WithFields(logrus.Fields{
			"module": "rest",
			"func":   "StartProcessWithCorrelation",
			"error":  errs.Message,
		}).Error("Error obteniendo los datos")

		//http.Error(w, string(utils.JSONErrorResponse(http.StatusOK, errs.Message, nil)), http.StatusOK)
		w.Write(utils.JSONErrorResponse(http.StatusOK, errs.Message, []utils.ErrorDetail{{Message: errs.Description}}))
		return
	}
	logrus.WithFields(logrus.Fields{
		"module":   "rest",
		"func":     "StartProcessWithCorrelation",
		"cantidad": process,
	}).Info("Datos obtenidos correctamente")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Operación exitosa", process))
}
func (h *ProcessInstancesHandler) GetProcessInstance(w http.ResponseWriter, r *http.Request) {
	containerId := r.Header.Get("x-containerId")
	processInstanceId := r.Header.Get("x-processInstanceId")
	apiKey := r.Header.Get("x-userkie")

	w.Header().Set("Content-Type", "application/json")
	processInstanceIdInt, err := strconv.Atoi(processInstanceId)
	if err != nil {
		http.Error(w, "Invalid processInstanceId", http.StatusBadRequest)
		return
	}
	process, err := h.ProcessInstancesService.GetProcessInstance(containerId, processInstanceIdInt, apiKey)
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
func (h *ProcessInstancesHandler) GetProcessInstances(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	page := query.Get("page")
	pageSize := query.Get("pageSize")
	containerId := r.Header.Get("x-containerId")
	apiKey := r.Header.Get("x-userkie")

	w.Header().Set("Content-Type", "application/json")

	process, errs := h.ProcessInstancesService.GetProcessInstances(containerId, page, pageSize, apiKey)
	if errs.Type == "external" {
		logrus.WithFields(logrus.Fields{
			"module": "rest",
			"func":   "StartProcessWithCorrelation",
			"error":  errs.Message,
		}).Error("Error obteniendo los datos")

		//http.Error(w, string(utils.JSONErrorResponse(http.StatusOK, errs.Message, nil)), http.StatusOK)
		w.Write(utils.JSONErrorResponse(http.StatusOK, errs.Message, []utils.ErrorDetail{{Message: errs.Description}}))
		return
	}

	logrus.WithFields(logrus.Fields{
		"module":   "services",
		"func":     "GetProcessInstances",
		"cantidad": process,
	}).Info("Datos obtenidos correctamente")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Operación exitosa", process))
}
func (h *ProcessInstancesHandler) GetVariables(w http.ResponseWriter, r *http.Request) {
	containerId := r.Header.Get("x-containerId")
	processInstanceId := r.Header.Get("x-processInstanceId")
	apiKey := r.Header.Get("x-userkie")

	w.Header().Set("Content-Type", "application/json")
	processInstanceIdInt, err := strconv.Atoi(processInstanceId)
	if err != nil {
		http.Error(w, "Invalid processInstanceId", http.StatusBadRequest)
		return
	}
	process, err := h.ProcessInstancesService.GetVariables(containerId, processInstanceIdInt, apiKey)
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
