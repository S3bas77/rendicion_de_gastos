package rest

import (
	"GoTest/internal/modules/kieserver/application"
	"GoTest/internal/utils"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/sirupsen/logrus"
)

type StartRequestHandler struct {
	service *application.RequestService
}

func NewStartRequestHandler(service *application.RequestService) *StartRequestHandler {
	return &StartRequestHandler{service: service}
}

// Start inicia una nueva instancia de proceso en KIE Server.
// @Summary Iniciar instancia de proceso
// @Description Inicia una nueva instancia de proceso en KIE Server con los datos proporcionados.
// @Tags KIEServer
// @Accept json
// @Produce json
// @Param x-containerId header string true "ID del contenedor"
// @Param x-processId header string true "ID del proceso"
// @Param x-correlationKey header string false "Correlation Key"
// @Param x-userkie header string true "API Key de usuario KIE"
// @Param variables body object true "Variables del proceso"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Router /kie/process/request/start [post]
func (h *StartRequestHandler) Start(w http.ResponseWriter, r *http.Request) {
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
	variables["correlationkey"] = correlationKey
	w.Header().Set("Content-Type", "application/json")
	errs := h.service.Start(containerId, processId, correlationKey, apiKey, variables)
	if errs.ErrorApp == true {
		logrus.WithFields(logrus.Fields{
			"module": "rest",
			"func":   "Start",
			"error":  errs.Message,
		}).Error("Error al inciar instancia del flujo")

		http.Error(w, string(utils.JSONErrorResponse(errs.Status, errs.Description, nil)), errs.Status)
		return
	}
	logrus.WithFields(logrus.Fields{
		"module":   "rest",
		"func":     "Start",
		"cantidad": 0,
	}).Info("Instancia iniciada")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Operación exitosa", nil))

}

// GetTaskByGroup obtiene las tareas asignadas a un grupo.
// @Summary Obtener tareas por grupo
// @Description Obtiene las tareas asignadas a un grupo específico en KIE Server.
// @Tags KIEServer
// @Accept json
// @Produce json
// @Param x-groupName header string true "Solicitantes,Responsables-Areas,Responsables-Proyectos, Autorizador-Direccion,Tesoreria,Contabilidad,Cliente"
// @Param x-userkie header string true "API Key de usuario KIE"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Router /kie/process/tasks/group [get]
func (h *StartRequestHandler) GetTaskByGroup(w http.ResponseWriter, r *http.Request) {
	groupName := r.Header.Get("x-groupName")
	apiKey := r.Header.Get("x-userkie")

	w.Header().Set("Content-Type", "application/json")
	result, errs := h.service.GetTaskByGroup(groupName, apiKey)
	if errs.ErrorApp == true {
		logrus.WithFields(logrus.Fields{
			"module": "rest",
			"func":   "GetTaskByGroup",
			"error":  errs.Message,
		}).Error("Error al obtener las tareas")

		http.Error(w, string(utils.JSONErrorResponse(errs.Status, errs.Description, nil)), errs.Status)
		return
	}
	logrus.WithFields(logrus.Fields{
		"module":   "rest",
		"func":     "GetTaskByGroup",
		"cantidad": 0,
	}).Info("Instancia iniciada")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Operación exitosa", result))

}

// UpdateTask actualiza el estado de una tarea.
// @Summary Actualizar tarea
// @Description Actualiza el estado de una tarea específica en KIE Server.
// @Tags KIEServer
// @Accept json
// @Produce json
// @Param x-containerId header string true "ID del contenedor"
// @Param x-taskInstanceId header int true "ID de la instancia de tarea"
// @Param x-status header string true "claimed,started,stopped,suspended,released"
// @Param x-api-key header string true "API Key"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Router /kie/process/tasks/update [put]
func (h *StartRequestHandler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	containerId := r.Header.Get("x-containerId")
	taskInstanceIdStr := r.Header.Get("x-taskInstanceId")
	status := r.Header.Get("x-status")
	apiKey := r.Header.Get("x-api-key")

	taskInstanceId, err := strconv.Atoi(taskInstanceIdStr)
	if err != nil {
		http.Error(w, "Invalid taskInstanceId", http.StatusBadRequest)
		return
	}
	var variables map[string]interface{}
	errbody := json.NewDecoder(r.Body).Decode(&variables)
	if errbody != nil {
		http.Error(w, "Body inválido", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	errs := h.service.UpdateTask(containerId, status, apiKey, taskInstanceId, variables)
	if errs.ErrorApp == true {
		logrus.WithFields(logrus.Fields{
			"module": "rest",
			"func":   "UpdateTask",
			"error":  errs.Message,
		}).Error("Error al actualizar de esta la tarea")
		http.Error(w, string(utils.JSONErrorResponse(errs.Status, errs.Description, nil)), errs.Status)
		return
	}
	logrus.WithFields(logrus.Fields{
		"module":   "rest",
		"func":     "UpdateTask",
		"cantidad": 0,
	}).Info("Tarea actualizada")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Operación exitosa", nil))

}
