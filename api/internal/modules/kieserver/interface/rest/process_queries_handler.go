package rest

import (
	"GoTest/internal/modules/kieserver/application/usecase"
	"GoTest/internal/modules/kieserver/domain/models"
	"GoTest/internal/utils"

	"net/http"

	"github.com/sirupsen/logrus"
)

type ProcessQueriesHandler struct {
	ProcessQueriesService *usecase.ProcessQueriesService
}

func NewProcessQueriesHandler(taskService *usecase.ProcessQueriesService) *ProcessQueriesHandler {
	return &ProcessQueriesHandler{ProcessQueriesService: taskService}
}

func (h *ProcessQueriesHandler) ObtenerTasks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	apiKey := r.Header.Get("x-userkie")
	status := r.Header.Get("x-status")
	tasks, err := h.ProcessQueriesService.ConsultarTasks(status, apiKey)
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
		"func":     "ObtenerTasks",
		"cantidad": len(tasks),
	}).Info("Datos obtenidos correctamente")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Operación exitosa", tasks))

}

func (h *ProcessQueriesHandler) GetAllProcessDefinitions(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	apiKey := r.Header.Get("x-userkie")
	processDefinitions, err := h.ProcessQueriesService.GetAllProcessDefinitions(apiKey)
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
		"func":     "ObtenerTasks",
		"cantidad": len(processDefinitions),
	}).Info("Datos obtenidos correctamente")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Operación exitosa", processDefinitions))
}

func (h *ProcessQueriesHandler) GetProcessInstances(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	status := r.Header.Get("x-status")
	//apiKey := r.Header.Get("x-initiator")
	//apiKey := r.Header.Get("x-processName")
	//apiKey := r.Header.Get("x-page")
	//apiKey := r.Header.Get("x-pageSize")
	apiKey := r.Header.Get("x-userkie")

	/* numStatus, err := strconv.Atoi(status)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module": "services",
			"func":   "ObtenerTasks",
			"error":  err.Error(),
		}).Error("Error obteniendo los datos")

		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error obteniendo los datos", nil)), http.StatusInternalServerError)
		return
	} */

	//var filter = models.ProcessQueryFilter{Status: numStatus}
	var filter = models.ProcessQueryFilter{Status: status}

	processDefinitions, err := h.ProcessQueriesService.GetProcessInstances(filter, apiKey)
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
		"func":     "ObtenerTasks",
		"cantidad": len(processDefinitions),
	}).Info("Datos obtenidos correctamente")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Operación exitosa", processDefinitions))
}
func (h *ProcessQueriesHandler) GetTasksInstancesAdmins(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	status := r.Header.Get("x-status")
	apiKey := r.Header.Get("x-userkie")

	processDefinitions, err := h.ProcessQueriesService.GetTasksInstancesAdmins(status, apiKey)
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
		"func":     "ObtenerTasks",
		"cantidad": len(processDefinitions),
	}).Info("Datos obtenidos correctamente")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Operación exitosa", processDefinitions))
}
