package rest

import (
	"GoTest/internal/utils"
	"net/http"

	"github.com/sirupsen/logrus"
)

type RetainerHandler struct {
	data string
}

func NewRetainerHandler(data string) *RetainerHandler {
	data = "{}"
	return &RetainerHandler{data: data}
}

func (h *RetainerHandler) PostRetainer(w http.ResponseWriter, r *http.Request) {

	/* 	containerId := r.Header.Get("x-containerId")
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
	   	} */
	w.Header().Set("Content-Type", "application/json")
	/* 	resp, err := h.TaskService.GetTaskInstance(containerId, taskInstanceIdInt, apiKey)
	   	if err != nil {
	   		logrus.WithFields(logrus.Fields{
	   			"module": "services",
	   			"func":   "ClaimTask",
	   			"error":  err.Error(),
	   		}).Error("Error obteniendo los datos")

	   		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error obteniendo los datos", nil)), http.StatusInternalServerError)
	   		return
	   	} */

	logrus.WithFields(logrus.Fields{
		"module":   "services",
		"func":     "ClaimTask",
		"cantidad": "",
	}).Info("Datos obtenidos correctamente")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Operación exitosa", ""))
}
