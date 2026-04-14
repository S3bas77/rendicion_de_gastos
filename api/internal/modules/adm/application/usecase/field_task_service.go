package usecase

import (
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/modules/adm/domain/ports"
	portkieserver "GoTest/internal/modules/kieserver/domain/ports"

	"github.com/sirupsen/logrus"
)

type FieldTaskService struct {
	apiPortKieserver portkieserver.ProcessInstancesServerAPI
	apiPortRepo      ports.SyncProcessVariablesPort
}
type FieldTask struct {
	FieldName  string      `json:"VarName"`
	FieldValue interface{} `json:"VarValue"`
	FieldType  string      `json:"VarType"`
	FieldOrder int         `json:"VarOrder"`
}

func NewFieldTaskService(apiPortKieserver portkieserver.ProcessInstancesServerAPI, apiPortRepo ports.SyncProcessVariablesPort) *FieldTaskService {
	return &FieldTaskService{apiPortKieserver: apiPortKieserver, apiPortRepo: apiPortRepo}
}
func (s *FieldTaskService) GetFieldTask(containerId string, processInstanceIdInt int, processId string, apiKey string) ([]FieldTask, error) {

	varKieServer, err := s.apiPortKieserver.GetVariables(containerId, processInstanceIdInt, apiKey)
	condicion := map[string]interface{}{
		"process_id": processId,
		"active":     "true",
	}
	variables, err := s.apiPortRepo.GetByProcessId(condicion)
	var datos []models.ProcessVariable = variables
	var fieldTaskValue []FieldTask
	for _, data := range datos {
		for key, value := range varKieServer {
			if key == data.VarName {
				fieldTaskValue = append(fieldTaskValue, FieldTask{
					FieldName:  data.LabelName,
					FieldValue: value,
					FieldType:  data.VarType,
					FieldOrder: data.VarOrder,
				})
			}
		}
	}

	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module": "services",
			"func":   "GetAllVariables",
			"error":  err.Error(),
		}).Error("Error obteniendo las variables")

		return nil, err
	}

	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module": "services",
			"func":   "ObtenerTasks",
			"error":  err.Error(),
		}).Error("Error obteniendo los datos")
		return nil, err
	}
	return fieldTaskValue, nil
}
