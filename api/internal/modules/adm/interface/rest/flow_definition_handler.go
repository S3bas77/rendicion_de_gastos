package rest

import (
	"GoTest/internal/modules/adm/application/usecase"
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/utils"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/sirupsen/logrus"
)

type FlowDefinitionHandler struct {
	FlowDefinitionService *usecase.FlowDefinitionService
}

func NewFlowDefinitionHandler(FlowDefinitionService *usecase.FlowDefinitionService) *FlowDefinitionHandler {
	return &FlowDefinitionHandler{FlowDefinitionService: FlowDefinitionService}
}

func (s *FlowDefinitionHandler) Crear(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")
	var variables models.FlowDefinition
	errBody := json.NewDecoder(r.Body).Decode(&variables)
	if errBody != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Request body no válido", nil)), http.StatusInternalServerError)
		return
	}
	err := s.FlowDefinitionService.Crear(&variables)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module": "rest",
			"func":   "Crear",
			"error":  err.Error(),
		}).Error("Error creando solicitud")

		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error creando solicitud", nil)), http.StatusInternalServerError)
		return
	}

	logrus.WithFields(logrus.Fields{
		"module":   "rest",
		"func":     "Crear",
		"cantidad": "",
	}).Info("Datos creados correctamente")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Operación exitosa", variables))

}
func (s *FlowDefinitionHandler) ObtenerTodos(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	todos, err := s.FlowDefinitionService.ObtenerTodos()

	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module": "handler",
			"func":   "ObtenerTodos",
			"error":  err.Error(),
		}).Error("Error obteniendo usuarios")

		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error obteniendo usuarios", nil)), http.StatusInternalServerError)
		return
	}

	logrus.WithFields(logrus.Fields{
		"module":   "handler",
		"func":     "ObtenerTodos",
		"cantidad": err,
	}).Info("Datos obtenidos correctamente")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Operación exitosa", todos))
}
func (s *FlowDefinitionHandler) ObtenerPorID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "id")
	if idParam == "" {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID no proporcionado", nil)), http.StatusBadRequest)
		return
	}

	// Convertir ID a entero
	id, err := strconv.Atoi(idParam)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", nil)), http.StatusBadRequest)
		return
	}

	definitions, err := s.FlowDefinitionService.ObtenerPorID(uint(id))

	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module": "rest",
			"func":   "ObtenerPorID",
			"error":  err.Error(),
		}).Error("Error obteniendo definicion")

		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error obteniendo definicion", nil)), http.StatusInternalServerError)
		return
	}

	logrus.WithFields(logrus.Fields{
		"module":   "rest",
		"func":     "ObtenerPorID",
		"cantidad": err,
	}).Info("Datos obtenidos correctamente")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Operación exitosa", definitions))
}
func (s *FlowDefinitionHandler) Actualizar(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var variables models.FlowDefinition
	errBody := json.NewDecoder(r.Body).Decode(&variables)
	if errBody != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Request body no válido", nil)), http.StatusInternalServerError)
		return
	}
	err := s.FlowDefinitionService.Actualizar(&variables)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module": "handler",
			"func":   "rest",
			"error":  err.Error(),
		}).Error("Error creando solicitud")

		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error creando solicitud", nil)), http.StatusInternalServerError)
		return
	}

	logrus.WithFields(logrus.Fields{
		"module":   "handler",
		"func":     "rest",
		"cantidad": "",
	}).Info("Datos obtenidos correctamente")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Operación exitosa", variables))
}
