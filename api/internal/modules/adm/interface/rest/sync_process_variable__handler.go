package rest

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/adm/application/usecase"
	"GoTest/internal/utils"
	"net/http"

	"github.com/sirupsen/logrus"
)

type SyncProcessVariablesHandler struct {
	SyncService *usecase.SyncProcessVariablesService
	Config      *config.Config
}

func NewSyncVariablesInputsOutputsHandler(service *usecase.SyncProcessVariablesService, cfg *config.Config) *SyncProcessVariablesHandler {
	return &SyncProcessVariablesHandler{SyncService: service, Config: cfg}
}

// GetAllVariables devuelve todas las variables definidas de un proceso KIE.
//
// @Summary Obtener variables del proceso
// @Description Devuelve todas las variables configuradas para un proceso dado en KIE.
// @Tags Variables
// @Accept json
// @Produce json
// @Param x-containerId header string true "ID del contenedor KIE"
// @Param x-processId header string true "ID del proceso KIE"
// @Param x-api-key header string true "API Key para autorización"
// @Success 200 {object} utils.SuccessResponse "Variables obtenidas correctamente"
// @Failure 500 {object} utils.ErrorResponse "Error interno del servidor"
// @Router /api/v1/admin/variables [get]
func (h *SyncProcessVariablesHandler) GetAllVariables(w http.ResponseWriter, r *http.Request) {
	containerId := r.Header.Get("x-containerId")
	processId := r.Header.Get("x-processId")
	apiKey := r.Header.Get("x-api-key")
	w.Header().Set("Content-Type", "application/json")
	variables, err := h.SyncService.GetAllVariables(containerId, processId, h.Config, apiKey)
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
		"func":     "GetAllVariables",
		"cantidad": len(variables),
	}).Info("Variables obtenidas correctamente")
	w.Header().Set("Content-Type", "application/json")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Operación exitosa", variables))
}
func (h *SyncProcessVariablesHandler) GetVariableByProcessId(w http.ResponseWriter, r *http.Request) {
	processId := r.Header.Get("x-processId")
	w.Header().Set("Content-Type", "application/json")
	if processId == "" {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID no proporcionado", nil)), http.StatusBadRequest)
		return
	}
	variable, err := h.SyncService.GetVariableByProcessId(processId)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module": "services",
			"func":   "GetAllVariables",
			"error":  err.Error(),
		}).Error("Error obteniendo las variables")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Variable no encontrada", nil)), http.StatusNotFound)
		return
	}
	logrus.WithFields(logrus.Fields{
		"module":   "services",
		"func":     "GetVariableByProcessId",
		"cantidad": len(variable),
	}).Info("Variables obtenidas correctamente")
	w.Header().Set("Content-Type", "application/json")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Operación exitosa", variable))
}
func (h *SyncProcessVariablesHandler) UpdateAllVariables(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	h.SyncService.UpdateAllVariable(r.Body)
	logrus.WithFields(logrus.Fields{
		"module":   "services",
		"func":     "GetVariableByProcessId",
		"cantidad": "",
	}).Info("Variables obtenidas correctamente")
	w.Header().Set("Content-Type", "application/json")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Operación exitosa", ""))
}
func (h *SyncProcessVariablesHandler) UpdateVariable(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	h.SyncService.UpdateVariable(r.Body)
	logrus.WithFields(logrus.Fields{
		"module":   "services",
		"func":     "GetVariableByProcessId",
		"cantidad": "",
	}).Info("Variables obtenidas correctamente")
	w.Header().Set("Content-Type", "application/json")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Operación exitosa", ""))

}
