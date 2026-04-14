package rest

import (
	"GoTest/internal/modules/adm/application/usecase"
	"GoTest/internal/utils"
	"net/http"
	"strconv"

	"github.com/sirupsen/logrus"
)

type FieldTaskHandler struct {
	FieldTaskService *usecase.FieldTaskService
}

func NewFieldTaskHandler(taskService *usecase.FieldTaskService) *FieldTaskHandler {
	return &FieldTaskHandler{FieldTaskService: taskService}
}

func (h *FieldTaskHandler) GetFieldTask(w http.ResponseWriter, r *http.Request) {
	// GetFieldTask obtiene datos dinámicos de una tarea basada en encabezados personalizados.
	//
	// @Summary Obtener campos dinámicos de una tarea
	// @Description Devuelve los datos de entrada para una tarea específica, identificada por containerId, processInstanceId y processId
	// @Tags FieldTask
	// @Accept json
	// @Produce json
	// @Param x-containerId header string true "ID del contenedor"
	// @Param x-processInstanceId header integer true "ID de la instancia de proceso"
	// @Param x-processId header string true "ID del proceso"
	// @Param x-api-key header string true "Clave API para autorización"
	// @Success 200 {object} utils.SuccessResponse "Datos obtenidos exitosamente"
	// @Failure 400 {object} utils.ErrorResponse "Parámetro inválido"
	// @Failure 500 {object} utils.ErrorResponse "Error interno del servidor"
	// @Router /admin/field/task [get]

	containerId := r.Header.Get("x-containerId")
	processInstanceId := r.Header.Get("x-processInstanceId")
	processId := r.Header.Get("x-processId")
	apiKey := r.Header.Get("x-api-key")

	w.Header().Set("Content-Type", "application/json")
	processInstanceIdInt, err := strconv.Atoi(processInstanceId)
	if err != nil {
		http.Error(w, "Invalid processInstanceId", http.StatusBadRequest)
		return
	}
	process, err := h.FieldTaskService.GetFieldTask(containerId, processInstanceIdInt, processId, apiKey)

	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module": "services",
			"func":   "GetFieldTask",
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
