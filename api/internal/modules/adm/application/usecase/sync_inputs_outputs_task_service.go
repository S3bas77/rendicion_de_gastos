package usecase

import (
	"GoTest/internal/config"
	"GoTest/internal/logger"
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/modules/adm/domain/ports"
	modKieserver "GoTest/internal/modules/kieserver/domain/ports"
	"fmt"

	"github.com/sirupsen/logrus"
)

type SyncInputsOutputsTaskService struct {
	port             ports.TaskInputOutputPort
	apiPortKieserver modKieserver.ProcessAndTaskDefinitionsServiceAPI
}

func NewSyncInputsOutputsTaskService(port ports.TaskInputOutputPort, apiPortKieserver modKieserver.ProcessAndTaskDefinitionsServiceAPI) *SyncInputsOutputsTaskService {
	return &SyncInputsOutputsTaskService{port: port, apiPortKieserver: apiPortKieserver}
}

func (s *SyncInputsOutputsTaskService) GetAllInputsOutputs(containerId string, processId string, cfg *config.Config, apiKey string) ([]models.TaskInputsOutputs, error) {

	inputsOutputsTask, _ := s.apiPortKieserver.GetUserTasksDefinitions(containerId, processId, apiKey) //..GetTaskInputsOutputs(containerId, processId, cfg)
	variablesListIn := make([]models.TaskInputsOutputs, 0)
	variablesListOut := make([]models.TaskInputsOutputs, 0)
	var inputsOutputs []interface{}
	if inputsOutputsTask != nil {
		tasksRaw, ok := inputsOutputsTask["task"].([]interface{})
		if !ok {
			fmt.Println("Error")
		}
		inputsOutputs = tasksRaw

		for _, task := range inputsOutputs {
			taskMap, ok := task.(map[string]interface{})
			if !ok {
				continue
			}
			/* for varNameIn, varTypeIn := range task.TaskInputMappings {
				if varTypeIn != "Object" {
					variablesListIn = append(variablesListIn, models.TaskInputOutput{
						LabelName:      "",
						AssociatedName: task.AssociatedEntities[0],
						TaskName:       task.TaskName,
						ProcessID:      processId,
						Direction:      "INPUT",
						VarName:        varNameIn,
						VarType:        varTypeIn,
						VarOrder:       0,
						Active:         false,
					})
				}

			} */

			outputs, ok := taskMap["taskOutputMappings"].(map[string]interface{})
			logger.Log.Info("-----------", outputs)
			for varNameOut, varTypeOut := range outputs {
				if varTypeOut != "Object" {
					associatedEntities, ok := taskMap["associatedEntities"].([]interface{})
					if !ok {
						continue
					}
					var associatedNames []string
					for _, e := range associatedEntities {
						entity, ok := e.(string)
						if ok {
							associatedNames = append(associatedNames, entity)
							//fmt.Println("Entidad asociada:", entity)
						}
					}
					taskName := taskMap["task-name"]
					/* 				variablesListOut = append(variablesListOut, models.TaskInputsOutputs{
						LabelName:      "",
						AssociatedName: task.AssociatedEntities[0],
						TaskName:       task.TaskName,
						ProcessID:      processId,
						Direction:      "OUTPUT",
						VarName:        varNameOut,
						VarType:        varTypeOut,
						VarOrder:       0,
						Active:         false,
					}) */
					variablesListOut = append(variablesListOut, models.TaskInputsOutputs{
						LabelName:      "",
						AssociatedName: associatedNames[0],
						TaskName:       taskName.(string),
						ProcessID:      processId,
						Direction:      "OUTPUT",
						VarName:        varNameOut,
						VarType:        varTypeOut.(string),
						VarOrder:       0,
						Active:         false,
					})
				}

			}

			/* 		variablesList = append(variablesList, models.TaskInputsOutputs{
				LabelName: "",
				AssociatedName: task.AssociatedEntities[0],
				TaskName: task.TaskName,
				ProcessID: processId,
				Direction: tasks.TaskInputMappings[],

			}) */
		}
		fusionList := append(variablesListIn, variablesListOut...)
		for _, v := range fusionList {
			s.port.Create(&v)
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

func (s *SyncInputsOutputsTaskService) GetInputsOutputsByProcessId(taskName string, processId string) ([]models.TaskInputsOutputs, error) {

	condicion := map[string]interface{}{
		"process_id": processId,
		"task_name":  taskName,
		"active":     true,
	}
	variables, err := s.port.GetByTaskNameProcessId(condicion)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module": "services",
			"func":   "GetAllVariables",
			"error":  err.Error(),
		}).Error("Error obteniendo las variables")
		return nil, err
	}

	logrus.WithFields(logrus.Fields{
		"module":   "services",
		"func":     "GetAllVariables",
		"cantidad": len(variables),
	}).Info("Variables obtenidas correctamente")
	return variables, nil
}

func (s *SyncInputsOutputsTaskService) UpdateInputsOutputsTask(taskInput *models.TaskInputsOutputs) error {

	//exists, err := s.port.Exists(uint(taskInput.ID))
	outputResp, err := s.port.GetByID(uint(taskInput.ID))
	if err != nil {
		return err
	}
	outputResp.Active = taskInput.Active
	err = s.port.Update(outputResp)
	if err != nil {
		return err
	}
	return nil
}
