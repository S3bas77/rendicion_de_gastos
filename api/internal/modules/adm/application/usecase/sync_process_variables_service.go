package usecase

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/modules/adm/domain/ports"

	modKieserver "GoTest/internal/modules/kieserver/domain/ports"
	"encoding/json"
	"fmt"
	"io"
	"log"

	"github.com/sirupsen/logrus"
)

type SyncProcessVariablesService struct {
	port             ports.SyncProcessVariablesPort
	apiPortKieserver modKieserver.ProcessAndTaskDefinitionsServiceAPI
}

func NewSyncProcessVariablesService(port ports.SyncProcessVariablesPort, apiPortKieserver modKieserver.ProcessAndTaskDefinitionsServiceAPI) *SyncProcessVariablesService {
	return &SyncProcessVariablesService{port: port, apiPortKieserver: apiPortKieserver}
}

func (s *SyncProcessVariablesService) GetAllVariables(containerId string, processId string, cfg *config.Config, apiKey string) ([]models.ProcessVariable, error) {

	respProcesVariables, err := s.apiPortKieserver.GetProcessVariablesDefinitions(containerId, processId, apiKey) // kieserver.GetProcessVariables(containerId, processId, cfg)
	variablesRaw, ok := respProcesVariables["variables"].(map[string]interface{})
	if err != nil {
		fmt.Println("Error: 'task' no es un arreglo")
	}
	//tasksRaw, ok := inputsOutputsTask["task"].([]interface{})
	if !ok {
		fmt.Println("Error: 'task' no es un arreglo")
		//return err
	}

	variablesList := make([]models.ProcessVariable, 0)
	for variable, varType := range variablesRaw {

		variablesList = append(variablesList, models.ProcessVariable{
			ProcessId: processId,
			LabelName: "",
			VarName:   variable,
			VarType:   varType.(string),
			VarOrder:  0,
			Active:    false,
		})
	}
	for _, v := range variablesList {

		err := s.port.Create(&v)
		if err != nil {
			log.Printf("❌ Error insertando variable %+v: %v", v, err)
		}
	}

	condicion := map[string]interface{}{
		"process_id": processId,
	}
	variables, err := s.port.GetAll(condicion)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module": "services",
			"func":   "GetAllVariables",
			"error":  err.Error(),
		}).Error("Error obteniendo las variables")
		return nil, err
	}
	return variables, nil
}

func (s *SyncProcessVariablesService) GetVariableByProcessId(idParam string) ([]models.ProcessVariable, error) {

	condicion := map[string]interface{}{
		"process_id": idParam,
		"active":     "true",
	}
	variable, err := s.port.GetByProcessId(condicion)
	if err != nil {

		return nil, err
	}
	return variable, nil

}

func (s *SyncProcessVariablesService) CreateVariable(Body io.ReadCloser) error {
	var v models.ProcessVariable

	err := json.NewDecoder(Body).Decode(&v)
	if err != nil {
		return err
	}

	err = s.port.Create(&v)
	if err != nil {
		//http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error al insertar en la base de datos", nil)), http.StatusInternalServerError)
		return err
	}
	return nil
	//w.Header().Set("Content-Type", "application/json")
	//w.Write(utils.JSONResponse(http.StatusCreated, true, "Variable creada exitosamente", v))
}

// UpdateVariable actualiza una variable de proceso existente
func (s *SyncProcessVariablesService) UpdateAllVariable(Body io.ReadCloser) error {
	var variables []models.ProcessVariable

	err := json.NewDecoder(Body).Decode(&variables)
	if err != nil {
		//http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "Solicitud incorrecta", []utils.ErrorDetail{{Field: "body", Message: "JSON inválido"}})), http.StatusBadRequest)
		return err
	}
	for _, v := range variables {
		//fmt.Printf("Variable: %+v\n", v)
		/* if v.ID == 0 {
			http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID no proporcionado", nil)), http.StatusBadRequest)
			return
		} */

		err = s.port.Update(&v)
		if err != nil {
			//http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error al actualizar la base de datos", nil)), http.StatusInternalServerError)
			return err
		}

	}
	return nil
	//w.Header().Set("Content-Type", "application/json")
	//w.Write(utils.JSONResponse(http.StatusOK, true, "Variable actualizada exitosamente", variables))
}
func (s *SyncProcessVariablesService) UpdateVariable(Body io.ReadCloser) error {
	var variables models.ProcessVariable
	err := json.NewDecoder(Body).Decode(&variables)
	if err != nil {
		//http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "Solicitud incorrecta", []utils.ErrorDetail{{Field: "body", Message: "JSON inválido"}})), http.StatusBadRequest)
		return err
	}

	//fmt.Printf("Variable: %+v\n", v)
	/* if variables.ID == 0 {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID no proporcionado", nil)), http.StatusBadRequest)
		return
	}
	*/
	err = s.port.Update(&variables)
	if err != nil {
		//	http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error al actualizar la base de datos", nil)), http.StatusInternalServerError)
		return err
	}
	return nil
	//	w.Header().Set("Content-Type", "application/json")
	//	w.Write(utils.JSONResponse(http.StatusOK, true, "Variable actualizada exitosamente", variables))
}
