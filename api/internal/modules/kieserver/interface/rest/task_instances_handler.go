package rest

import (
	"GoTest/internal/modules/kieserver/application/usecase"
	"GoTest/internal/utils"
	"io"
	"log"
	"net/http"
	"strconv"

	"github.com/sirupsen/logrus"
)

type TaskInstancesHandler struct {
	TaskService *usecase.TaskInstancesService
}

func NewTaskInstancesHandler(taskService *usecase.TaskInstancesService) *TaskInstancesHandler {
	return &TaskInstancesHandler{TaskService: taskService}
}

func (h *TaskInstancesHandler) GetTaskInstance(w http.ResponseWriter, r *http.Request) {

	containerId := r.Header.Get("x-containerId")
	taskInstanceId := r.Header.Get("x-taskInstanceId")
	apiKey := r.Header.Get("x-api-key")
	taskInstanceIdInt, err := strconv.Atoi(taskInstanceId)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module": "services",
			"func":   "ClaimTask",
			"error":  err.Error(),
		}).Error("Invalid taskInstanceId")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "Invalid taskInstanceId", nil)), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	resp, err := h.TaskService.GetTaskInstance(containerId, taskInstanceIdInt, apiKey)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module": "services",
			"func":   "ClaimTask",
			"error":  err.Error(),
		}).Error("Error obteniendo los datos")

		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error obteniendo los datos", nil)), http.StatusInternalServerError)
		return
	}

	logrus.WithFields(logrus.Fields{
		"module":   "services",
		"func":     "ClaimTask",
		"cantidad": "",
	}).Info("Datos obtenidos correctamente")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Operación exitosa", resp))
}

/*
	 func (h *TaskInstancesHandler) DelegateTask(w http.ResponseWriter, r *http.Request) {
		containerId := utils.GetParam(r, "containerId")
		taskInstanceId, err := utils.GetIntParam(r, "taskInstanceId")
		if err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid taskInstanceId")
			return
		}
		targetUser := utils.GetParam(r, "targetUser")
		if err := h.TaskService.DelegateTask(containerId, taskInstanceId, targetUser); err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to delegate task")
			return
		}
		utils.RespondWithJSON(w, http.StatusOK, nil)
	}

	func (h *TaskInstancesHandler) ExitTask(w http.ResponseWriter, r *http.Request) {
		containerId := utils.GetParam(r, "containerId")
		taskInstanceId, err := utils.GetIntParam(r, "taskInstanceId")
		if err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid taskInstanceId")
			return
		}
		if err := h.TaskService.ExitTask(containerId, taskInstanceId); err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to exit task")
			return
		}
		utils.RespondWithJSON(w, http.StatusOK, nil)
	}

	func (h *TaskInstancesHandler) StartTask(w http.ResponseWriter, r *http.Request) {
		containerId := utils.GetParam(r, "containerId")
		taskInstanceId, err := utils.GetIntParam(r, "taskInstanceId")
		if err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid taskInstanceId")
			return
		}
		if err := h.TaskService.StartTask(containerId, taskInstanceId); err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to start task")
			return
		}
		utils.RespondWithJSON(w, http.StatusOK, nil)
	}

	func (h *TaskInstancesHandler) StopTask(w http.ResponseWriter, r *http.Request) {
		containerId := utils.GetParam(r, "containerId")
		taskInstanceId, err := utils.GetIntParam(r, "taskInstanceId")
		if err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid taskInstanceId")
			return
		}
		if err := h.TaskService.StopTask(containerId, taskInstanceId); err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to stop task")
			return
		}
		utils.RespondWithJSON(w, http.StatusOK, nil)
	}

	func (h *TaskInstancesHandler) SuspendTask(w http.ResponseWriter, r *http.Request) {
		containerId := utils.GetParam(r, "containerId")
		taskInstanceId, err := utils.GetIntParam(r, "taskInstanceId")
		if err != nil {
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid taskInstanceId")
			return
		}
		if err := h.TaskService.SuspendTask(containerId, taskInstanceId); err != nil {
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to suspend task")
			return
		}
		utils.RespondWithJSON(w, http.StatusOK, nil)
	}

	func (h *TaskInstancesHandler) ResumeTask(w http.ResponseWriter, r *http.Request) {
		containerId :
			return
		}
		if err := h.TaskService.SuspendTask(containerId, taskInstanceId); err != nil {
			logrus.WithFields(logrus.Fields{"error": err}).Error("Failed to suspend task")
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to suspend task")
			return
		}
		utils.RespondWithJSON(w, http.StatusOK, nil)
	}

	func (h *TaskInstancesHandler) ResumeTask(w http.ResponseWriter, r *http.Request) {
		containerId := utils.GetParam(r, "containerId")
		taskInstanceId, err := utils.GetIntParam(r, "taskInstanceId")
		if err != nil {
			logrus.WithFields(logrus.Fields{"error": err}).Error("Invalid taskInstanceId")
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid taskInstanceId")
			return
		}
		if err := h.TaskService.ResumeTask(containerId, taskInstanceId); err != nil {
			logrus.WithFields(logrus.Fields{"error": err}).Error("Failed to resume task")
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to resume task")
			return
		}
		utils.RespondWithJSON(w, http.StatusOK, nil)
	}

	func (h *TaskInstancesHandler) FailTask(w http.ResponseWriter, r *http.Request) {
		containerId := utils.GetParam(r, "containerId")
		taskInstanceId, err := utils.GetIntParam(r, "taskInstanceId")
		if err != nil {
			logrus.WithFields(logrus.Fields{"error": err}).Error("Invalid taskInstanceId")
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid taskInstanceId")
			return
		}
		if err := h.TaskService.FailTask(containerId, taskInstanceId); err != nil {
			logrus.WithFields(logrus.Fields{"error": err}).Error("Failed to fail task")
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to fail task")
			return
		}
		utils.RespondWithJSON(w, http.StatusOK, nil)
	}

	func (h *TaskInstancesHandler) SkipTask(w http.ResponseWriter, r *http.Request) {
		containerId := utils.GetParam(r, "containerId")
		taskInstanceId, err := utils.GetIntParam(r, "taskInstanceId")
		if err != nil {
			logrus.WithFields(logrus.Fields{"error": err}).Error("Invalid taskInstanceId")
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid taskInstanceId")
			return
		}
		if err := h.TaskService.SkipTask(containerId, taskInstanceId); err != nil {
			logrus.WithFields(logrus.Fields{"error": err}).Error("Failed to skip task")
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to skip task")
			return
		}
		utils.RespondWithJSON(w, http.StatusOK, nil)
	}

	func (h *TaskInstancesHandler) ReleaseTask(w http.ResponseWriter, r *http.Request) {
		containerId := utils.GetParam(r, "containerId")
		taskInstanceId, err := utils.GetIntParam(r, "taskInstanceId")
		if err != nil {
			logrus.WithFields(logrus.Fields{"error": err}).Error("Invalid taskInstanceId")
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid taskInstanceId")
			return
		}
		if err := h.TaskService.ReleaseTask(containerId, taskInstanceId); err != nil {
			logrus.WithFields(logrus.Fields{"error": err}).Error("Failed to release task")
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to release task")
			return
		}
		utils.RespondWithJSON(w, http.StatusOK, nil)
	}

	func (h *TaskInstancesHandler) ActivateTask(w http.ResponseWriter, r *http.Request) {
		containerId := utils.GetParam(r, "containerId")
		taskInstanceId, err := utils.GetIntParam(r, "taskInstanceId")
		if err != nil {
			logrus.WithFields(logrus.Fields{"error": err}).Error("Invalid taskInstanceId")
			utils.RespondWithError(w, http.StatusBadRequest, "Invalid taskInstanceId")
			return
		}
		if err := h.TaskService.ActivateTask(containerId, taskInstanceId); err != nil {
			logrus.WithFields(logrus.Fields{"error": err}).Error("Failed to activate task")
			utils.RespondWithError(w, http.StatusInternalServerError, "Failed to activate task")
			return
		}
		utils.RespondWithJSON(w, http.StatusOK, nil)
	}
*/
func (h *TaskInstancesHandler) UpdateStates(w http.ResponseWriter, r *http.Request) {

	containerId := r.Header.Get("x-containerId")
	taskInstanceId := r.Header.Get("x-taskInstanceId")
	status := r.Header.Get("x-status")
	apiKey := r.Header.Get("x-api-key")

	var body []byte
	if status == "completed" {
		if r.Body == nil {
			http.Error(w, "Request sin body", http.StatusBadRequest)
			return
		}
		log.Println("URL: " + containerId + "-" + taskInstanceId + "-" + status + "-" + apiKey)
		bodyBytes, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "Error leyendo body", http.StatusInternalServerError)
			return
		}
		body = bodyBytes
		//.Println("URL: "+containerId+"-"+taskInstanceId+"-"+status+"-"+apiKey+"-"+string(body))
		defer r.Body.Close()
	}

	taskInstanceIdInt, err := strconv.Atoi(taskInstanceId)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module": "services",
			"func":   "ClaimTask",
			"error":  err.Error(),
		}).Error("Invalid taskInstanceId")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "Invalid taskInstanceId", nil)), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	err = h.TaskService.UpdateStates(containerId, taskInstanceIdInt, status, apiKey, body)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module": "services",
			"func":   "ClaimTask",
			"error":  err.Error(),
		}).Error("Error obteniendo los datos")

		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error obteniendo los datos", nil)), http.StatusInternalServerError)
		return
	}

	logrus.WithFields(logrus.Fields{
		"module":   "services",
		"func":     "ClaimTask",
		"cantidad": err,
	}).Info("Datos obtenidos correctamente")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Operación exitosa", err))
}
